fn main() {
    if let Err(error) = aqua::app::run() {
        eprintln!("aqua: {error}");
        std::process::exit(1);
    }
}
