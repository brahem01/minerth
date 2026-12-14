mod game;
mod net;

use clap::Parser;

#[derive(Parser, Debug)]
#[command(name = "minerth-server", about = "Authoritative Minerth game server")]
struct Args {
    #[arg(short = 'p', long, default_value_t = 4040)]
    port: u16,

    #[arg(short = 'x', long, default_value_t = 20)]
    width: u32,

    #[arg(short = 'y', long, default_value_t = 20)]
    height: u32,

    #[arg(short = 'n', long, num_args = 1..)]
    teams: Vec<String>,

    #[arg(short = 'c', long, default_value_t = 1)]
    slots: u32,

    #[arg(short = 't', long, default_value_t = 100)]
    speed: u32,

    #[arg(short = 's', long)]
    seed: Option<u64>,
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let args = Args::parse();
    tracing_subscriber::fmt()
        .with_env_filter(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| tracing_subscriber::EnvFilter::new("info")),
        )
        .init();

    tracing::info!(
        width = args.width,
        height = args.height,
        port = args.port,
        teams = ?args.teams,
        slots = args.slots,
        speed = args.speed,
        seed = ?args.seed,
        "Minerth server initialized"
    );

    Ok(())
}
