use thiserror::Error;

#[derive(Debug, Error)]
pub enum AquaError {
    #[error("I/O operation failed: {0}")]
    Io(#[from] std::io::Error),

    #[error("required command '{0}' was not found on PATH")]
    MissingCommand(String),

    #[error("command '{program}' failed with exit code {code:?}")]
    CommandFailed { program: String, code: Option<i32> },

    #[error("invalid package specification: {0}")]
    InvalidPackageSpec(String),

    #[error("search query must not be empty or contain control characters")]
    InvalidSearchQuery,

    #[error("no available versions found for package '{0}' in configured APT repositories")]
    NoAvailableVersions(String),

    #[error("package '{package}' has no available version in the '{channel}' channel")]
    NoVersionsInChannel { package: String, channel: String },

    #[error(
        "version '{version}' of package '{package}' is not available in configured APT repositories"
    )]
    VersionNotFound { package: String, version: String },

    #[error("invalid release channel: {0}")]
    InvalidReleaseChannel(String),

    #[error("the --version option requires exactly one package")]
    VersionRequiresSinglePackage,

    #[error("version selection was cancelled")]
    SelectionCancelled,

    #[error("dpkg reported an inconsistent package database")]
    InconsistentPackageState,
}

pub type Result<T> = std::result::Result<T, AquaError>;
