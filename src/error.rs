use thiserror::Error;

#[derive(Debug, Error)]
pub enum AquaError {
    #[error("I/O operation failed: {0}")]
    Io(#[from] std::io::Error),

    #[error("required command '{0}' was not found on PATH")]
    MissingCommand(String),

    #[error("command '{program}' failed with exit code {code:?}")]
    CommandFailed {
        program: String,
        code: Option<i32>,
    },

    #[error("invalid package specification: {0}")]
    InvalidPackageSpec(String),

    #[error("search query must not be empty or contain control characters")]
    InvalidSearchQuery,

    #[error("dpkg reported an inconsistent package database")]
    InconsistentPackageState,
}

pub type Result<T> = std::result::Result<T, AquaError>;
