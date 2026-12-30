use std::fmt;

use crate::error::{AquaError, Result};

/// A package name or an APT package selector such as name:amd64=1.2-3.
#[derive(Clone, Debug, Eq, PartialEq)]
pub struct PackageSpec(String);

impl PackageSpec {
    pub fn parse(value: impl Into<String>) -> Result<Self> {
        let value = value.into();
        let bytes = value.as_bytes();

        let valid_edges = bytes
            .first()
            .is_some_and(u8::is_ascii_alphanumeric)
            && bytes.last().is_some_and(u8::is_ascii_alphanumeric);
        let valid_characters = bytes
            .iter()
            .all(|byte| byte.is_ascii_alphanumeric() || b"+.-:=~".contains(byte));

        if !valid_edges || !valid_characters {
            return Err(AquaError::InvalidPackageSpec(value));
        }

        Ok(Self(value))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

impl fmt::Display for PackageSpec {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str(&self.0)
    }
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct InstalledPackage {
    pub name: String,
    pub version: String,
}

#[cfg(test)]
mod tests {
    use super::PackageSpec;

    #[test]
    fn accepts_common_package_selectors() {
        for value in [
            "ripgrep",
            "libssl3:amd64",
            "demo=1:2.3-1",
            "libfoo+bar",
        ] {
            assert!(PackageSpec::parse(value).is_ok(), "{value}");
        }
    }

    #[test]
    fn rejects_option_injection_action_suffixes_and_whitespace() {
        for value in [
            "--no-install",
            "two words",
            "pkg;id",
            "pkg\nname",
            "ripgrep+",
            "ripgrep-",
            "",
        ] {
            assert!(PackageSpec::parse(value).is_err(), "{value:?}");
        }
    }
}
