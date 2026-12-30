use clap::{Parser, Subcommand};

#[derive(Debug, Parser)]
#[command(
    name = "aqua",
    version,
    about = "A powerful package manager for Percent Linux and Debian-based systems",
    long_about = "Aqua provides version-aware package selection, release channels, and a focused command interface while APT and dpkg currently perform Debian package transactions."
)]
pub struct Cli {
    #[command(subcommand)]
    pub command: Commands,
}

#[derive(Debug, Subcommand)]
pub enum Commands {
    /// Refresh package indexes.
    Update,

    /// Install one or more packages, choosing a release when no version is specified.
    Install {
        #[arg(required = true, value_name = "PACKAGE")]
        packages: Vec<String>,
        /// Install an exact version. This option requires exactly one package.
        #[arg(long, value_name = "VERSION")]
        version: Option<String>,
        /// Select the latest available version from a release channel.
        #[arg(long, value_name = "CHANNEL", value_parser = ["stable", "testing", "unstable"])]
        channel: Option<String>,
        /// Show the planned transaction without changing the system.
        #[arg(long)]
        simulate: bool,
    },

    /// List all versions currently available in configured repositories.
    Versions {
        #[arg(value_name = "PACKAGE")]
        package: String,
    },

    /// Remove packages while keeping their configuration files.
    Remove {
        #[arg(required = true, value_name = "PACKAGE")]
        packages: Vec<String>,
        #[arg(long)]
        simulate: bool,
    },

    /// Remove packages and their system configuration files.
    Purge {
        #[arg(required = true, value_name = "PACKAGE")]
        packages: Vec<String>,
        #[arg(long)]
        simulate: bool,
    },

    /// Upgrade installed packages.
    Upgrade {
        /// Allow dependency changes, matching apt-get dist-upgrade.
        #[arg(long)]
        full: bool,
        #[arg(long)]
        simulate: bool,
    },

    /// Search the configured APT package indexes.
    Search {
        #[arg(value_name = "QUERY")]
        query: String,
    },

    /// Display package metadata from APT.
    Show {
        #[arg(value_name = "PACKAGE")]
        package: String,
    },

    /// List installed packages from the dpkg database.
    List,

    /// Remove automatically installed packages that are no longer required.
    Autoremove {
        /// Also purge configuration files of removed packages.
        #[arg(long)]
        purge: bool,
        #[arg(long)]
        simulate: bool,
    },

    /// Remove downloaded package archives from APT's cache.
    Clean,

    /// Check APT's dependency state.
    Check,

    /// Run basic APT and dpkg health checks.
    Doctor,
}
