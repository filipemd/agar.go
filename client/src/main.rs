use raylib::prelude::*;

use crate::game::Game;

mod protocol;
mod server_output;
mod game;


const SCREEN_WIDTH: i32=640;
const SCREEN_HEIGHT: i32=640;

fn main() -> Result<(), Box<dyn std::error::Error>> {
	let args: Vec<String> = std::env::args().collect();

	let options = ewebsock::Options::default();
	// Conecta com WebSockets
	let default_url = String::from("ws://localhost:8080/ws");
	let url = args.get(1).unwrap_or(&default_url);
	
	let (mut sender, receiver) = ewebsock::connect(url, options)?;

	let (mut rl, thread) = raylib::init()
		.size(SCREEN_WIDTH, SCREEN_HEIGHT)
		.title("Hello, World")
		.msaa_4x()
		.log_level(TraceLogLevel::LOG_ERROR)
		.build();

	let mut game = Game::default();
	
	let mut game_state: Option<protocol::GameState> = None;

	rl.set_target_fps(60);
	while !rl.window_should_close() {
		match receiver.try_recv() {
		Some(ewebsock::WsEvent::Message(msg)) => {
			match msg {
			ewebsock::WsMessage::Binary(content) => {
				match server_output::handle_server_output(&content) {
				Ok(state) => game_state=Some(state),
				Err(err) => {
					eprintln!("Error handling server output: {}.", err);
					break;
				}
				}
			}
			msg => {
				eprintln!("Message of type {:?} is not handled.", msg);
			}
			}
		},
		Some(ewebsock::WsEvent::Error(err)) => {
			eprintln!("Error recieving WebSocket message: {}", err);
			break;
		},
		_ => {
		},
		}

		if game.over {
			println!("Game over!");
			break;
		}

		game.update(&rl, &mut sender);

		let mut d = rl.begin_drawing(&thread);

		d.clear_background(Color::WHITE);

		if let Some(ref game_state) = game_state {
			game.draw(&mut d, &game_state);
		}
	}

	sender.close();

	Ok(())
}