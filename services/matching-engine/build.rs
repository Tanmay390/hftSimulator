// services/matching-engine-rust/build.rs
fn main() -> Result<(), Box<dyn std::error::Error>> {
    tonic_build::configure()
        .compile(
            &["proto/v1/order.proto", "proto/v1/trade.proto"],
            &["proto/v1"],
        )?;
    Ok(())
}