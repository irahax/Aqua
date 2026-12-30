use std::sync::Arc;

use clap::Parser;

use crate::backend::DebianBackend;
use crate::cli::{Cli, Commands};
use crate::domain::PackageSpec;
use crate::error::{AquaError, Result};
use crate::process::SystemCommandRunner;

pub fn run() -> Result<()> {
    let cli = Cli::parse();
    let runner = Arc::new(SystemCommandRunner);
    let backend = DebianBackend::new(runner);

    match cli.command {
        Commands::Update => backend.apt.update(),

        Commands::Install { packages, simulate } => {
            let packages = parse_packages(packages)?;
            backend.apt.install(&packages, simulate)
        }

        Commands::Remove { packages, simulate } => {
            let packages = parse_packages(packages)?;
            backend.apt.remove(&packages, simulate)
        }

        Commands::Purge { packages, simulate } => {
            let packages = parse_packages(packages)?;
            backend.apt.purge(&packages, simulate)
        }

        Commands::Upgrade { full, simulate } => backend.apt.upgrade(full, simulate),

        Commands::Search { query } => {
            let output = backend.apt.search(&query)?;
            print!("{output}");
            Ok(())
        }

        Commands::Show { package } => {
            let package = PackageSpec::parse(package)?;
            let output = backend.apt.show(&package)?;
            print!("{output}");
            Ok(())
        }

        Commands::List => {
            let mut packages = backend.dpkg.installed_packages()?;
            packages.sort_by(|left, right| left.name.cmp(&right.name));

            println!("{:<42} VERSION", "PACKAGE");
            for package in packages {
                println!("{:<42} {}", package.name, package.version);
            }
            Ok(())
        }

        Commands::Autoremove { purge, simulate } => backend.apt.autoremove(purge, simulate),
        Commands::Clean => backend.apt.clean(),
        Commands::Check => backend.apt.check(),

        Commands::Doctor => {
            backend.apt.check()?;
            let audit = backend.dpkg.audit()?;

            if audit.trim().is_empty() {
                println!("APT dependency check: OK");
                println!("dpkg database audit: OK");
                Ok(())
            } else {
                eprintln!("dpkg reported package database issues:");
                eprintln!("{audit}");
                Err(AquaError::InconsistentPackageState)
            }
        }
    }
}

fn parse_packages(values: Vec<String>) -> Result<Vec<PackageSpec>> {
    values.into_iter().map(PackageSpec::parse).collect()
}
