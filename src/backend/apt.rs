use std::ffi::OsString;
use std::sync::Arc;

use debversion::Version;

use crate::domain::{sort_versions_desc, PackageSpec, PackageVersion, ReleaseChannel};
use crate::error::{AquaError, Result};
use crate::process::{CommandRunner, CommandSpec, OutputMode};

pub struct AptBackend {
    runner: Arc<dyn CommandRunner>,
}

impl AptBackend {
    pub fn new(runner: Arc<dyn CommandRunner>) -> Self {
        Self { runner }
    }

    fn apt_get(&self, args: Vec<OsString>, requires_root: bool) -> Result<()> {
        let spec = CommandSpec::new("apt-get", args, requires_root);
        let result = self.runner.execute(&spec, OutputMode::Inherit)?;
        result.ensure_success("apt-get")
    }

    fn apt_cache(&self, args: Vec<OsString>) -> Result<String> {
        let spec = CommandSpec::new("apt-cache", args, false);
        let result = self.runner.execute(&spec, OutputMode::Capture)?;
        result.ensure_success("apt-cache")?;
        Ok(result.stdout)
    }

    pub fn update(&self) -> Result<()> {
        self.apt_get(vec!["update".into()], true)
    }

    pub fn install(
        &self,
        packages: &[PackageSpec],
        simulate: bool,
        target_release: Option<ReleaseChannel>,
    ) -> Result<()> {
        let mut args = Vec::new();

        if let Some(channel) = target_release {
            args.push("-t".into());
            args.push(channel.as_str().into());
        }

        args.push("install".into());

        if simulate {
            args.push("--simulate".into());
        }

        args.extend(
            packages
                .iter()
                .map(|package| OsString::from(package.as_str())),
        );

        self.apt_get(args, true)
    }

    /// Return all versions exposed by the currently configured APT indexes.
    pub fn available_versions(&self, package: &PackageSpec) -> Result<Vec<PackageVersion>> {
        let output = self.apt_cache(vec!["madison".into(), package.as_str().into()])?;
        let mut versions = parse_madison_output(&output, package.as_str());
        sort_versions_desc(&mut versions);

        if versions.is_empty() {
            return Err(AquaError::NoAvailableVersions(package.to_string()));
        }

        Ok(versions)
    }

    /// Read APT's current candidate version for the package, if one exists.
    pub fn candidate_version(&self, package: &PackageSpec) -> Result<Option<String>> {
        let output = self.apt_cache(vec!["policy".into(), package.as_str().into()])?;

        Ok(output.lines().find_map(|line| {
            let value = line.trim().strip_prefix("Candidate:")?.trim();
            (!value.is_empty() && value != "(none)").then(|| value.to_owned())
        }))
    }

    pub fn remove(&self, packages: &[PackageSpec], simulate: bool) -> Result<()> {
        self.package_action("remove", packages, simulate)
    }

    pub fn purge(&self, packages: &[PackageSpec], simulate: bool) -> Result<()> {
        self.package_action("purge", packages, simulate)
    }

    fn package_action(
        &self,
        action: &str,
        packages: &[PackageSpec],
        simulate: bool,
    ) -> Result<()> {
        let mut args = vec![OsString::from(action)];

        if simulate {
            args.push("--simulate".into());
        }

        args.extend(
            packages
                .iter()
                .map(|package| OsString::from(package.as_str())),
        );

        self.apt_get(args, true)
    }

    pub fn upgrade(&self, full: bool, simulate: bool) -> Result<()> {
        let action = if full { "dist-upgrade" } else { "upgrade" };
        let mut args = vec![OsString::from(action)];

        if simulate {
            args.push("--simulate".into());
        }

        self.apt_get(args, true)
    }

    pub fn autoremove(&self, purge: bool, simulate: bool) -> Result<()> {
        let mut args = vec![OsString::from("autoremove")];

        if purge {
            args.push("--purge".into());
        }
        if simulate {
            args.push("--simulate".into());
        }

        self.apt_get(args, true)
    }

    pub fn clean(&self) -> Result<()> {
        self.apt_get(vec!["clean".into()], true)
    }

    pub fn check(&self) -> Result<()> {
        self.apt_get(vec!["check".into()], false)
    }

    pub fn search(&self, query: &str) -> Result<String> {
        if query.trim().is_empty() || query.starts_with('-') || query.chars().any(char::is_control)
        {
            return Err(AquaError::InvalidSearchQuery);
        }

        self.apt_cache(vec!["search".into(), query.into()])
    }

    pub fn show(&self, package: &PackageSpec) -> Result<String> {
        self.apt_cache(vec!["show".into(), package.as_str().into()])
    }
}

fn parse_madison_output(output: &str, requested_package: &str) -> Vec<PackageVersion> {
    let mut versions = Vec::new();

    for line in output.lines() {
        let mut fields = line.splitn(3, '|');
        let Some(name) = fields.next() else {
            continue;
        };
        let Some(version) = fields.next() else {
            continue;
        };
        let Some(repository) = fields.next() else {
            continue;
        };

        if !matches_package_name(name.trim(), requested_package) {
            continue;
        }

        let version = version.trim();
        if version.is_empty() || version.parse::<Version>().is_err() {
            continue;
        }

        let repository = repository.trim();
        let entry = PackageVersion {
            version: version.to_owned(),
            channel: ReleaseChannel::from_repository(repository),
            repository: repository.to_owned(),
        };

        if !versions.contains(&entry) {
            versions.push(entry);
        }
    }

    versions
}

fn matches_package_name(returned: &str, requested: &str) -> bool {
    let (returned_name, returned_arch) = returned.split_once(':').unwrap_or((returned, ""));
    let (requested_name, requested_arch) = requested.split_once(':').unwrap_or((requested, ""));

    returned_name == requested_name
        && (requested_arch.is_empty()
            || returned_arch.is_empty()
            || returned_arch == requested_arch)
}

#[cfg(test)]
mod tests {
    use super::parse_madison_output;
    use crate::domain::ReleaseChannel;

    #[test]
    fn parses_and_classifies_madison_versions() {
        let output = concat!(
            "firefox | 128.0-1 | https://repo.example/dists/stable/main/binary-amd64/Packages\n",
            "firefox | 129.0~beta1-1 | https://repo.example/dists/testing/main/binary-amd64/Packages\n",
            "firefox | 130.0~nightly-1 | https://repo.example/dists/unstable/main/binary-amd64/Packages\n",
            "firefox-esr | 115.0-1 | https://repo.example/dists/stable/main/binary-amd64/Packages\n"
        );

        let versions = parse_madison_output(output, "firefox");

        assert_eq!(versions.len(), 3);
        assert!(versions.iter().any(|item| {
            item.version == "128.0-1" && item.channel == Some(ReleaseChannel::Stable)
        }));
        assert!(versions.iter().any(|item| {
            item.version == "129.0~beta1-1" && item.channel == Some(ReleaseChannel::Testing)
        }));
        assert!(versions.iter().any(|item| {
            item.version == "130.0~nightly-1" && item.channel == Some(ReleaseChannel::Unstable)
        }));
    }

    #[test]
    fn respects_explicit_architecture_when_apt_reports_it() {
        let output = concat!(
            "demo:amd64 | 1.0-1 | https://repo.example/dists/stable/main\n",
            "demo:arm64 | 2.0-1 | https://repo.example/dists/stable/main\n"
        );

        let versions = parse_madison_output(output, "demo:amd64");

        assert_eq!(versions.len(), 1);
        assert_eq!(versions[0].version, "1.0-1");
    }

    #[test]
    fn ignores_malformed_and_unrelated_rows() {
        let output = "not-a-row\nother-package | 1.0-1 | stable/main\n";
        assert!(parse_madison_output(output, "firefox").is_empty());
    }
}
