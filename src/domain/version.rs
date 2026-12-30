use std::cmp::Ordering;
use std::fmt;

use debversion::Version;

/// The three Aqua release channels. The channel name maps to the matching
/// APT suite in the configured repository sources.
#[derive(Clone, Copy, Debug, Eq, Hash, Ord, PartialEq, PartialOrd)]
pub enum ReleaseChannel {
    Stable,
    Testing,
    Unstable,
}

impl ReleaseChannel {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Stable => "stable",
            Self::Testing => "testing",
            Self::Unstable => "unstable",
        }
    }

    pub fn parse(value: &str) -> Option<Self> {
        match value.to_ascii_lowercase().as_str() {
            "stable" => Some(Self::Stable),
            "testing" => Some(Self::Testing),
            "unstable" => Some(Self::Unstable),
            _ => None,
        }
    }

    /// Identify a channel from a repository/suite description emitted by APT.
    pub fn from_repository(repository: &str) -> Option<Self> {
        let normalized = repository.to_ascii_lowercase();
        let tokens: Vec<&str> = normalized
            .split(|character: char| !character.is_ascii_alphanumeric())
            .collect();

        // Check unstable first: its name contains the word "stable".
        if tokens.contains(&"unstable") {
            Some(Self::Unstable)
        } else if tokens.contains(&"testing") {
            Some(Self::Testing)
        } else if tokens.contains(&"stable") {
            Some(Self::Stable)
        } else {
            None
        }
    }
}

impl fmt::Display for ReleaseChannel {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str(self.as_str())
    }
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct PackageVersion {
    pub version: String,
    pub channel: Option<ReleaseChannel>,
    pub repository: String,
}

/// Compare using Debian's version algorithm, including epochs and tilde
/// ordering. A lexical fallback is only used defensively for invalid data.
pub fn compare_debian_versions(left: &str, right: &str) -> Ordering {
    match (left.parse::<Version>(), right.parse::<Version>()) {
        (Ok(left), Ok(right)) => left.cmp(&right),
        _ => left.cmp(right),
    }
}

pub fn sort_versions_desc(versions: &mut [PackageVersion]) {
    versions.sort_by(|left, right| {
        compare_debian_versions(&right.version, &left.version)
            .then_with(|| channel_rank(left.channel).cmp(&channel_rank(right.channel)))
            .then_with(|| left.repository.cmp(&right.repository))
    });
}

pub fn latest_in_channel(
    versions: &[PackageVersion],
    channel: ReleaseChannel,
) -> Option<&PackageVersion> {
    versions
        .iter()
        .filter(|item| item.channel == Some(channel))
        .max_by(|left, right| compare_debian_versions(&left.version, &right.version))
}

/// Stable is preferred even when Testing or Unstable contains a newer release.
/// If Stable is unavailable, use APT's Candidate, then the newest indexed version.
pub fn recommended_version_index(
    versions: &[PackageVersion],
    apt_candidate: Option<&str>,
) -> Option<usize> {
    let latest_stable = versions
        .iter()
        .enumerate()
        .filter(|(_, item)| item.channel == Some(ReleaseChannel::Stable))
        .max_by(|(_, left), (_, right)| {
            compare_debian_versions(&left.version, &right.version)
        })
        .map(|(index, _)| index);

    if latest_stable.is_some() {
        return latest_stable;
    }

    if let Some(candidate) = apt_candidate {
        if let Some(index) = versions.iter().position(|item| item.version == candidate) {
            return Some(index);
        }
    }

    versions
        .iter()
        .enumerate()
        .max_by(|(_, left), (_, right)| {
            compare_debian_versions(&left.version, &right.version)
        })
        .map(|(index, _)| index)
}

fn channel_rank(channel: Option<ReleaseChannel>) -> u8 {
    match channel {
        Some(ReleaseChannel::Stable) => 0,
        Some(ReleaseChannel::Testing) => 1,
        Some(ReleaseChannel::Unstable) => 2,
        None => 3,
    }
}

#[cfg(test)]
mod tests {
    use super::{
        compare_debian_versions, recommended_version_index, sort_versions_desc, PackageVersion,
        ReleaseChannel,
    };

    fn entry(version: &str, channel: Option<ReleaseChannel>) -> PackageVersion {
        PackageVersion {
            version: version.to_owned(),
            channel,
            repository: format!("repo/{channel:?}"),
        }
    }

    #[test]
    fn classifies_release_channels_without_mistaking_unstable_for_stable() {
        assert_eq!(
            ReleaseChannel::from_repository("https://repo.example/dists/stable/main"),
            Some(ReleaseChannel::Stable)
        );
        assert_eq!(
            ReleaseChannel::from_repository("https://repo.example/dists/testing/main"),
            Some(ReleaseChannel::Testing)
        );
        assert_eq!(
            ReleaseChannel::from_repository("https://repo.example/dists/unstable/main"),
            Some(ReleaseChannel::Unstable)
        );
    }

    #[test]
    fn compares_versions_with_debian_ordering() {
        assert!(compare_debian_versions("1.0~rc1-1", "1.0-1").is_lt());
        assert!(compare_debian_versions("1:1.0-1", "9.9-9").is_gt());
    }

    #[test]
    fn sorts_versions_newest_first_using_debian_ordering() {
        let mut versions = vec![
            entry("1.0-1", Some(ReleaseChannel::Stable)),
            entry("1.0~rc1-1", Some(ReleaseChannel::Testing)),
            entry("2.0-1", Some(ReleaseChannel::Unstable)),
        ];

        sort_versions_desc(&mut versions);

        assert_eq!(versions[0].version, "2.0-1");
        assert_eq!(versions[1].version, "1.0-1");
        assert_eq!(versions[2].version, "1.0~rc1-1");
    }

    #[test]
    fn recommends_stable_even_when_unstable_is_newer() {
        let versions = vec![
            entry("3.0-1", Some(ReleaseChannel::Unstable)),
            entry("2.9-1", Some(ReleaseChannel::Stable)),
            entry("2.8-1", Some(ReleaseChannel::Testing)),
        ];

        assert_eq!(
            recommended_version_index(&versions, Some("3.0-1")),
            Some(1)
        );
    }

    #[test]
    fn uses_apt_candidate_when_no_stable_release_is_available() {
        let versions = vec![
            entry("3.0-1", Some(ReleaseChannel::Unstable)),
            entry("2.9-1", None),
        ];

        assert_eq!(
            recommended_version_index(&versions, Some("2.9-1")),
            Some(1)
        );
    }
}
