use std::ffi::OsString;
use std::sync::Arc;

use crate::domain::PackageSpec;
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

    pub fn install(&self, packages: &[PackageSpec], simulate: bool) -> Result<()> {
        self.package_action("install", packages, simulate)
    }

    pub fn remove(&self, packages: &[PackageSpec], simulate: bool) -> Result<()> {
        self.package_action("remove", packages, simulate)
    }

    pub fn purge(&self, packages: &[PackageSpec], simulate: bool) -> Result<()> {
        self.package_action("purge", packages, simulate)
    }

    fn package_action(&self, action: &str, packages: &[PackageSpec], simulate: bool) -> Result<()> {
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
        if query.trim().is_empty()
            || query.starts_with('-')
            || query.chars().any(char::is_control)
        {
            return Err(AquaError::InvalidSearchQuery);
        }

        self.apt_cache(vec!["search".into(), query.into()])
    }

    pub fn show(&self, package: &PackageSpec) -> Result<String> {
        self.apt_cache(vec!["show".into(), package.as_str().into()])
    }
}
