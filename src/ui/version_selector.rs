use std::io::{self, IsTerminal, Write};

use crate::domain::{PackageVersion, ReleaseChannel};
use crate::error::{AquaError, Result};

const SOULLESS: (u8, u8, u8) = (26, 22, 15);
const WOOD_BARK: (u8, u8, u8) = (48, 39, 30);
const BROWN_BEAR: (u8, u8, u8) = (76, 65, 54);
const CHOCOLATE_CHIP: (u8, u8, u8) = (109, 94, 79);
const TEXT: (u8, u8, u8) = (232, 220, 200);
const MUTED: (u8, u8, u8) = (155, 147, 135);
const RED: (u8, u8, u8) = (165, 29, 50);

pub fn select_version(
    package: &str,
    versions: &[PackageVersion],
    recommended_index: usize,
) -> Result<PackageVersion> {
    if versions.is_empty() || recommended_index >= versions.len() {
        return Err(AquaError::NoAvailableVersions(package.to_owned()));
    }

    let stdin = io::stdin();
    let stdout = io::stdout();

    if !stdin.is_terminal() || !stdout.is_terminal() {
        let selected = &versions[recommended_index];
        eprintln!(
            "aqua: non-interactive input; selecting recommended {} for {}",
            selected.version, package
        );
        return Ok(selected.clone());
    }

    loop {
        display_versions(package, versions, recommended_index);
        print!(
            "{} ",
            paint(
                "Select a release [number / Enter = recommended / q = cancel]:",
                TEXT,
                true
            )
        );
        io::stdout().flush()?;

        let mut input = String::new();
        if stdin.read_line(&mut input)? == 0 {
            return Err(AquaError::SelectionCancelled);
        }

        let input = input.trim();
        if input.is_empty() {
            return Ok(versions[recommended_index].clone());
        }
        if input.eq_ignore_ascii_case("q") {
            return Err(AquaError::SelectionCancelled);
        }

        match input.parse::<usize>() {
            Ok(choice) if (1..=versions.len()).contains(&choice) => {
                return Ok(versions[choice - 1].clone());
            }
            _ => eprintln!("aqua: enter a number from 1 to {}", versions.len()),
        }
    }
}

pub fn display_versions(package: &str, versions: &[PackageVersion], recommended_index: usize) {
    let ansi = io::stdout().is_terminal();

    println!("{}", banner(ansi));
    println!(
        "{} {}",
        paint_on("PACKAGE", TEXT, WOOD_BARK, ansi),
        paint(package, TEXT, ansi)
    );
    println!(
        "{}",
        paint(
            "────────────────────────────────────────────────────────────────────────",
            BROWN_BEAR,
            ansi
        )
    );
    println!(
        " {:>3}  {:<24} {:<11} {}",
        paint("NO.", MUTED, ansi),
        paint("VERSION", MUTED, ansi),
        paint("CHANNEL", MUTED, ansi),
        paint("SOURCE", MUTED, ansi)
    );

    for (index, item) in versions.iter().enumerate() {
        let channel = match item.channel {
            Some(ReleaseChannel::Stable) => "STABLE",
            Some(ReleaseChannel::Testing) => "TESTING",
            Some(ReleaseChannel::Unstable) => "UNSTABLE",
            None => "EXTERNAL",
        };
        let channel_color = match item.channel {
            Some(ReleaseChannel::Stable) => TEXT,
            Some(ReleaseChannel::Testing) => CHOCOLATE_CHIP,
            Some(ReleaseChannel::Unstable) => RED,
            None => MUTED,
        };
        let source = truncate(&item.repository, 52);
        let version_text = format!("{:<24}", item.version);
        let channel_text = format!("{channel:<11}");
        let marker = if index == recommended_index {
            paint("  RECOMMENDED", RED, ansi)
        } else {
            String::new()
        };

        println!(
            " {:>3}  {} {} {}{}",
            index + 1,
            paint(&version_text, TEXT, ansi),
            paint(&channel_text, channel_color, ansi),
            paint(&source, MUTED, ansi),
            marker
        );
    }

    println!(
        "{}",
        paint(
            "────────────────────────────────────────────────────────────────────────",
            BROWN_BEAR,
            ansi
        )
    );
    println!(
        "{}",
        paint(
            "Enter selects the recommended release. Explicit channel and version flags are available.",
            MUTED,
            ansi
        )
    );
}

fn banner(ansi: bool) -> String {
    if ansi {
        format!(
            "\x1b[48;2;{};{};{}m\x1b[38;2;{};{};{}m  AQUA  /  RELEASE SELECTION  \x1b[0m",
            SOULLESS.0, SOULLESS.1, SOULLESS.2, TEXT.0, TEXT.1, TEXT.2
        )
    } else {
        "AQUA  /  RELEASE SELECTION".to_owned()
    }
}

fn paint(value: &str, color: (u8, u8, u8), enabled: bool) -> String {
    if enabled {
        format!(
            "\x1b[38;2;{};{};{}m{}\x1b[0m",
            color.0, color.1, color.2, value
        )
    } else {
        value.to_owned()
    }
}

fn paint_on(
    value: &str,
    foreground: (u8, u8, u8),
    background: (u8, u8, u8),
    enabled: bool,
) -> String {
    if enabled {
        format!(
            "\x1b[48;2;{};{};{}m\x1b[38;2;{};{};{}m {} \x1b[0m",
            background.0,
            background.1,
            background.2,
            foreground.0,
            foreground.1,
            foreground.2,
            value
        )
    } else {
        value.to_owned()
    }
}

fn truncate(value: &str, limit: usize) -> String {
    let mut chars = value.chars();
    let prefix: String = chars.by_ref().take(limit).collect();

    if chars.next().is_some() {
        format!("{prefix}…")
    } else {
        prefix
    }
}
