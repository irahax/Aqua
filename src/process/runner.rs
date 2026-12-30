use std::ffi::OsString;
use std::process::{Command, Stdio};

use crate::error::{AquaError, Result};

use super::privilege;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum OutputMode {
    /// Inherit stdin, stdout, and stderr. Used for interactive APT operations.
    Inherit,
    /// Capture stdout and stderr. Used for queries and diagnostics.
    Capture,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct CommandSpec {
    pub program: String,
    pub args: Vec<OsString>,
    pub requires_root: bool,
}

impl CommandSpec {
    pub fn new(program: impl Into<String>, args: Vec<OsString>, requires_root: bool) -> Self {
        Self {
            program: program.into(),
            args,
            requires_root,
        }
    }
}

#[derive(Clone, Debug, Default, Eq, PartialEq)]
pub struct CommandResult {
    pub success: bool,
    pub code: Option<i32>,
    pub stdout: String,
    pub stderr: String,
}

impl CommandResult {
    pub fn ensure_success(&self, program: &str) -> Result<()> {
        if self.success {
            Ok(())
        } else {
            Err(AquaError::CommandFailed {
                program: program.to_owned(),
                code: self.code,
            })
        }
    }
}

pub trait CommandRunner: Send + Sync {
    fn execute(&self, spec: &CommandSpec, output_mode: OutputMode) -> Result<CommandResult>;
}

#[derive(Clone, Copy, Debug, Default)]
pub struct SystemCommandRunner;

impl CommandRunner for SystemCommandRunner {
    fn execute(&self, spec: &CommandSpec, output_mode: OutputMode) -> Result<CommandResult> {
        let use_sudo = spec.requires_root && !privilege::is_root()?;
        let launch_program = if use_sudo { "sudo" } else { &spec.program };

        let mut command = Command::new(launch_program);

        if use_sudo {
            command.arg("--").arg(&spec.program);
        }

        command.args(&spec.args);

        match output_mode {
            OutputMode::Inherit => {
                command.stdin(Stdio::inherit());
                command.stdout(Stdio::inherit());
                command.stderr(Stdio::inherit());

                let status = command
                    .status()
                    .map_err(|error| map_spawn_error(error, launch_program))?;

                Ok(CommandResult {
                    success: status.success(),
                    code: status.code(),
                    stdout: String::new(),
                    stderr: String::new(),
                })
            }
            OutputMode::Capture => {
                let output = command
                    .output()
                    .map_err(|error| map_spawn_error(error, launch_program))?;

                Ok(CommandResult {
                    success: output.status.success(),
                    code: output.status.code(),
                    stdout: String::from_utf8_lossy(&output.stdout).into_owned(),
                    stderr: String::from_utf8_lossy(&output.stderr).into_owned(),
                })
            }
        }
    }
}

fn map_spawn_error(error: std::io::Error, program: &str) -> AquaError {
    if error.kind() == std::io::ErrorKind::NotFound {
        AquaError::MissingCommand(program.to_owned())
    } else {
        AquaError::Io(error)
    }
}
