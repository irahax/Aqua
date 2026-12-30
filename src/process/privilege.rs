use std::fs;

use crate::error::Result;

/// Read the effective UID from procfs. The Debian backend is Linux-only.
pub fn is_root() -> Result<bool> {
    let status = fs::read_to_string("/proc/self/status")?;
    let uid_line = status
        .lines()
        .find(|line| line.starts_with("Uid:"))
        .ok_or_else(|| std::io::Error::other("could not find Uid in /proc/self/status"))?;

    let mut values = uid_line.split_whitespace().skip(1);
    let _real_uid = values.next();
    let effective_uid = values
        .next()
        .ok_or_else(|| std::io::Error::other("could not read effective UID"))?;

    Ok(effective_uid == "0")
}
