use std::sync::Arc;

use crate::process::CommandRunner;

use super::{apt::AptBackend, dpkg::DpkgBackend};

/// The Debian implementation composed from APT transactions and dpkg state queries.
pub struct DebianBackend {
    pub apt: AptBackend,
    pub dpkg: DpkgBackend,
}

impl DebianBackend {
    pub fn new(runner: Arc<dyn CommandRunner>) -> Self {
        Self {
            apt: AptBackend::new(Arc::clone(&runner)),
            dpkg: DpkgBackend::new(runner),
        }
    }
}
