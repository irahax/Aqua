use std::sync::Arc;

use clap::Parser;

use crate::backend::{apt::AptBackend, DebianBackend};
use crate::cli::{Cli, Commands};
use crate::domain::{
    latest_in_channel, recommended_version_index, InstalledPackage, PackageSpec, ReleaseChannel,
};
use crate::error::{AquaError, Result};
use crate::process::SystemCommandRunner;

pub fn run() -> Result<()> {
    let cli = Cli::parse();
    let runner = Arc::new(SystemCommandRunner);
    let backend = DebianBackend::new(runner);

    match cli.command {
        Commands::Update => backend.apt.update(),

        Commands::Install {
            packages,
            version,
            channel,
            simulate,
        } => {
            let packages = parse_packages(packages)?;
            install_packages(&backend.apt, packages, version, channel, simulate)
        }

        Commands::Versions { package } => {
            let package = PackageSpec::parse(package)?;
            let versions = backend.apt.available_versions(&package)?;
            let candidate = backend.apt.candidate_version(&package)?;
            let recommended = recommended_version_index(&versions, candidate.as_deref())
                .ok_or_else(|| AquaError::NoAvailableVersions(package.to_string()))?;
            crate::ui::version_selector::display_versions(
                package.as_str(),
                &versions,
                recommended,
            );
            Ok(())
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
            let mut packages: Vec<InstalledPackage> = backend.dpkg.installed_packages()?;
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

fn install_packages(
    apt: &AptBackend,
    packages: Vec<PackageSpec>,
    requested_version: Option<String>,
    requested_channel: Option<String>,
    simulate: bool,
) -> Result<()> {
    let channel = requested_channel
        .as_deref()
        .map(|value| {
            ReleaseChannel::parse(value)
                .ok_or_else(|| AquaError::InvalidReleaseChannel(value.to_owned()))
        })
        .transpose()?;

    if let Some(version) = requested_version {
        if packages.len() != 1 {
            return Err(AquaError::VersionRequiresSinglePackage);
        }

        let package = &packages[0];
        let available = apt.available_versions(package)?;
        let selected = available
            .iter()
            .find(|item| {
                item.version == version
                    && channel.is_none_or(|requested| item.channel == Some(requested))
            })
            .ok_or_else(|| AquaError::VersionNotFound {
                package: package.to_string(),
                version: version.clone(),
            })?;

        let selector = PackageSpec::parse(format!("{}={version}", package.as_str()))?;
        return apt.install(&[selector], simulate, channel.or(selected.channel));
    }

    let mut selectors = Vec::with_capacity(packages.len());
    let mut selected_channels = Vec::with_capacity(packages.len());

    for package in packages {
        let available = apt.available_versions(&package)?;

        let selected = if let Some(channel) = channel {
            latest_in_channel(&available, channel)
                .cloned()
                .ok_or_else(|| AquaError::NoVersionsInChannel {
                    package: package.to_string(),
                    channel: channel.to_string(),
                })?
        } else {
            let candidate = apt.candidate_version(&package)?;
            let recommended = recommended_version_index(&available, candidate.as_deref())
                .ok_or_else(|| AquaError::NoAvailableVersions(package.to_string()))?;

            crate::ui::version_selector::select_version(
                package.as_str(),
                &available,
                recommended,
            )?
        };

        if channel.is_some() {
            eprintln!(
                "aqua: selected {} from {} for {}",
                selected.version,
                selected
                    .channel
                    .map_or("external", |release| release.as_str()),
                package
            );
        }

        selectors.push(PackageSpec::parse(format!(
            "{}={}",
            package.as_str(),
            selected.version
        ))?);
        selected_channels.push(selected.channel.or(channel));
    }

    // Keep a single APT transaction. A target release is only supplied when
    // every selected package belongs to the same channel.
    let target_release = selected_channels
        .first()
        .copied()
        .filter(|first| selected_channels.iter().all(|item| item == first))
        .flatten();

    apt.install(&selectors, simulate, target_release)
}

fn parse_packages(values: Vec<String>) -> Result<Vec<PackageSpec>> {
    values.into_iter().map(PackageSpec::parse).collect()
}
