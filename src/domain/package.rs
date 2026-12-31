use std::fmt;

use debversion::Version;

use crate::error::{AquaError, Result};

/// A package name or an APT package selector such as name:amd64=1.2-3.
#[derive(Clone, Debug, Eq, PartialEq)]
pub struct PackageSpec(String);

impl PackageSpec {
    pub fn parse(value: impl Into<String>) -> Result<Self> {
        let value = value.into();
        let invalid = || AquaError::InvalidPackageSpec(value.clone());

        let (package_and_arch, version) = match value.split_once('=') {
            Some((selector, version)) if !version.is_empty() && !version.contains('=') => {
                if version.parse::<Version>().is_err() {
                    return Err(invalid());
                }
                (selector, Some(version))
            }
            Some(_) => return Err(invalid()),
            None => (value.as_str(), None),
        };

        let (name, architecture) = match package_and_arch.split_once(':') {
            Some((name, architecture))
                if !architecture.is_empty() && !architecture.contains(':') =>
            {
                (name, Some(architecture))
            }
            Some(_) => return Err(invalid()),
            None => (package_and_arch, None),
        };

        if !valid_debian_token(name, b"+.-")
            || name.len() < 2
            || architecture.is_some_and(|arch| !valid_debian_token(arch, b"-"))
            || version.is_some_and(|version| version.is_empty())
        {
            return Err(invalid());
        }

        Ok(Self(value))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

fn valid_debian_token(value: &str, extra: &[u8]) -> bool {
    let bytes = value.as_bytes();
    bytes.first().is_some_and(u8::is_ascii_lowercase)
        || bytes.first().is_some_and(u8::is_ascii_digit)
            && bytes.last().is_some_and(u8::is_ascii_alphanumeric)
            && bytes
                .iter()
                .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || extra.contains(byte))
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
            "libfoo:arm64=2.0~rc1-1",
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
            "pkg\\nname",
            "ripgrep+",
            "ripgrep-",
            "",
        ] {
            assert!(PackageSpec::parse(value).is_err(), "{value:?}");
        }
    }

    #[test]
    fn rejects_malformed_architecture_and_version_selectors() {
        for value in [
            "ripgrep:",
            "ripgrep:amd64:arm64",
            "ripgrep=1.0=2.0",
            "ripgrep=",
            "ripgrep=not-a-version",
            "Ripgrep",
            "r",
            "ripgrep:bad_arch",
        ] {
            assert!(PackageSpec::parse(value).is_err(), "{value:?}");
        }
    }
}
