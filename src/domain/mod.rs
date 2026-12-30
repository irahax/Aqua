pub mod package;
pub mod version;

pub use package::{InstalledPackage, PackageSpec};
pub use version::{
    compare_debian_versions, latest_in_channel, recommended_version_index, sort_versions_desc,
    PackageVersion, ReleaseChannel,
};
