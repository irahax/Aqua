use clap::{Parser, Subcommand};

#[derive(Debug, Parser)]
#[command(
    name = "aqua",
    version,
    about = "A modular package manager for Debian-based Linux systems",
    long_about = "Aqua provides its own command interface while delegating package transactions to APT and package-state queries to dpkg."
)]
pub struct Cli {
    #[command(subcommand)]
    pub command: Commands,
}

#[derive(Debug, Subcommand)]
pub enum Commands {
    /// Refresh package indexes.
    Update,

    /// Install one or more packages.
    Install {
        #[arg(required = true, value_name = "PACKAGE")]
        packages: Vec<String>,
        /// Show the planned transaction without changing the system.
        #[arg(long)]
        simulate: bool,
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
