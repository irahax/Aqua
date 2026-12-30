use std::fmt;

use crate::error::{AquaError, Result};

/// A package name or an APT package selector such as name:amd64=1.2-3.
#[derive(Clone, Debug, Eq, PartialEq)]
pub struct PackageSpec(String);

impl PackageSpec {
    pub fn parse(value: impl Into<String>) -> Result<Self> {
        let value = value.into();

        if value.is_empty()
            || value.starts_with('-')
            || !value
                .bytes()
                .all(|byte| byte.is_ascii_alphanumeric() || b"+.-:=~".contains(&byte))
        {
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
        for value in ["ripgrep", "libssl3:amd64", "demo=1:2.3-1", "libfoo++"] {
            assert!(PackageSpec::parse(value).is_ok(), "{value}");
        }
    }

    #[test]
    fn rejects_option_injection_and_whitespace() {
        for value in ["--no-install", "two words", "pkg;id", "pkg\nname", ""] {
            assert!(PackageSpec::parse(value).is_err(), "{value:?}");
        }
    }
}
