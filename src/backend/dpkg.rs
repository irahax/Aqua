use std::ffi::OsString;
use std::sync::Arc;

use crate::domain::InstalledPackage;
use crate::error::Result;
use crate::process::{CommandRunner, CommandSpec, OutputMode};

pub struct DpkgBackend {
    runner: Arc<dyn CommandRunner>,
}

impl DpkgBackend {
    pub fn new(runner: Arc<dyn CommandRunner>) -> Self {
        Self { runner }
    }

    pub fn installed_packages(&self) -> Result<Vec<InstalledPackage>> {
        // Build dpkg-query's format string without confusing Rust or shell interpolation.
        let format = concat!(
            "$",
            "{binary:Package}",
            "\\t$",
            "{Version}",
            "\\t$",
            "{db:Status-Abbrev}",
            "\\n"
        );
        let spec = CommandSpec::new(
            "dpkg-query",
            vec!["-W".into(), "-f".into(), OsString::from(format)],
            false,
        );
        let result = self.runner.execute(&spec, OutputMode::Capture)?;
        result.ensure_success("dpkg-query")?;

        Ok(parse_installed_packages(&result.stdout))
    }

    pub fn audit(&self) -> Result<String> {
        let spec = CommandSpec::new("dpkg", vec!["--audit".into()], false);
        let result = self.runner.execute(&spec, OutputMode::Capture)?;
        result.ensure_success("dpkg")?;
        Ok(result.stdout)
    }
}

fn parse_installed_packages(output: &str) -> Vec<InstalledPackage> {
    let mut packages = Vec::new();

    for line in output.lines() {
        let mut fields = line.split('\t');
        let Some(name) = fields.next() else {
            continue;
        };
        let Some(version) = fields.next() else {
            continue;
        };
        let status = fields.next().unwrap_or_default().trim();

        if status.starts_with("ii") && !name.is_empty() && !version.is_empty() {
            packages.push(InstalledPackage {
                name: name.to_owned(),
                version: version.to_owned(),
            });
        }
    }

    packages
}

#[cfg(test)]
mod tests {
    use super::parse_installed_packages;

    #[test]
    fn parses_only_fully_installed_packages() {
        let output = concat!(
            "bash\t5.2.15-2\t ii \n",
            "old-package\t1.0\t rc \n",
            "ripgrep\t14.1.0-1\t ii \n"
        );

        let packages = parse_installed_packages(output);
        assert_eq!(packages.len(), 2);
        assert_eq!(packages[0].name, "bash");
        assert_eq!(packages[1].name, "ripgrep");
    }

    #[test]
    fn ignores_malformed_rows() {
        assert!(parse_installed_packages("broken-row\n").is_empty());
    }
}
