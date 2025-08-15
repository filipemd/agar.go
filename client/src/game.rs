use raylib::core::*;
use raylib::prelude::{consts::*, *};

use ewebsock::WsSender;
use prost::Message;

use crate::{protocol, SCREEN_HEIGHT, SCREEN_WIDTH};

pub struct Game {
	camera: camera::Camera2D,
	pub over: bool,

	// Não queira saber pra que isso serve... É uma gambiarra horrorosa
	first_frame: bool,
}

impl Default for Game {
	fn default() -> Self {
		Game {
			camera: camera::Camera2D{
				zoom: 1.0,
				..Default::default()
			},
			over: false,

			first_frame: true,
		}
	}
}

fn draw_arrow(d: &mut RaylibDrawHandle, position: Vector2, angle: f32) {
	const DISTANCE: f32 = 35.0;
	const HEAD_SIZE: f32 = 10.0;
	const HEAD_ANGLE: f32 = 20.0;

	let radians = angle.to_radians();

	// Main line direction (x = cos, y = sin)
	let direction = Vector2::new(radians.cos(), radians.sin());
	let end = position + direction * DISTANCE;

	// Draw the main shaft
	d.draw_line_ex(position, end, 3.0, Color::BLACK);

	// Draw arrowhead lines
	let left = (angle - HEAD_ANGLE).to_radians();
	let right = (angle + HEAD_ANGLE).to_radians();

	let left_tip = end + Vector2::new(left.cos(), left.sin()) * -HEAD_SIZE;
	let right_tip = end + Vector2::new(right.cos(), right.sin()) * -HEAD_SIZE;

	d.draw_line_ex(end, left_tip, 3.0, Color::BLACK);
	d.draw_line_ex(end, right_tip, 3.0, Color::BLACK);
}

fn draw_player(d: &mut RaylibDrawHandle, player: &protocol::Player) -> Vector2 {
	let player_position = Vector2::new(
		player.position.unwrap_or_default().x,
		player.position.unwrap_or_default().y
	);

	let player_radius = player.size;

	d.draw_circle(player_position.x as i32, player_position.y as i32, player_radius, Color::CYAN);

	player_position
}

fn send_data(sender: &mut WsSender, data: protocol::ClientMessage) {
	let mut buf = Vec::new();
	buf.reserve(data.encoded_len());
	data.encode(&mut buf).unwrap();

	sender.send(ewebsock::WsMessage::Binary(buf))
}

impl Game {
	pub fn update(&self, rl: &RaylibHandle, sender: &mut WsSender) {
		if rl.is_key_pressed(KeyboardKey::KEY_RIGHT)  {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Right as i32, r#press: true});
		} else if rl.is_key_released(KeyboardKey::KEY_RIGHT)  {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Right as i32, r#press: false});
		}
		if rl.is_key_pressed(KeyboardKey::KEY_LEFT) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Left as i32, r#press: true});
		} else if rl.is_key_released(KeyboardKey::KEY_LEFT) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Left as i32, r#press: false});
		}

		if rl.is_key_pressed(KeyboardKey::KEY_UP) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Up as i32, r#press: true});
		} else if rl.is_key_released(KeyboardKey::KEY_UP) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Up as i32, r#press: false});
		} else if rl.is_key_pressed(KeyboardKey::KEY_DOWN) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Down as i32, r#press: true});
		} else if rl.is_key_released(KeyboardKey::KEY_DOWN) {
			send_data(sender, protocol::ClientMessage{r#move: protocol::Move::Down as i32, r#press: false});
		}
	}

	pub fn draw(&mut self, d: &mut RaylibDrawHandle, game_state: &protocol::GameState) {
		if !game_state.players.contains_key(&game_state.main_player_id) {
			if !self.first_frame {
				self.over=true;
			}
			self.first_frame=false;
			return
		}
		self.first_frame=true;

		let main_player = game_state.players[&game_state.main_player_id];
		let main_player_position = Vector2::new(
			main_player.position.unwrap_or_default().x,
			main_player.position.unwrap_or_default().y,
		);

		self.camera.zoom = 30.0 / main_player.size; // fine if you want zoom relative to size

		self.camera.target = main_player_position; // focus on the player
		self.camera.offset = Vector2::new(SCREEN_WIDTH as f32 / 2.0, SCREEN_HEIGHT as f32 / 2.0); // center on screen

		let mut d = d.begin_mode2D(self.camera);

		for dot in &game_state.dots {
			d.draw_circle(dot.x as i32, dot.y as i32, 4.0, Color::BLACK);
		}


		draw_player(&mut d, &main_player);

		let main_player_angle = game_state.main_player_angle;

		let radians = main_player_angle.to_radians();
		let arrow_point = Vector2::new(
			radians.cos()*main_player.size,
			radians.sin()*main_player.size,
		);

		draw_arrow(
			&mut d, 
			main_player_position+(arrow_point*1.2), 
			main_player_angle
		);

		for (id, player) in &game_state.players {
			if *id != game_state.main_player_id {
				draw_player(&mut d, player);
			}
		}
	}
}