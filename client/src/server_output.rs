use prost::Message;
use std::fmt;

use crate::protocol::{self, *};

#[derive(Debug)]
pub enum ServerOutputError {
	ServerError(ErrorCode, String),
	DecodeError(String),
	UnknownServerOutput
}

impl fmt::Display for ServerOutputError {
	fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
		match self {
			ServerOutputError::ServerError(code, err) => {
				write!(f, "error code {}: {}", code.as_str_name(), err)
			},
			ServerOutputError::DecodeError(err) => {
				write!(f, "decoding error in protobuf: {}", err)
			},
			ServerOutputError::UnknownServerOutput => {
				write!(f, "unknown server output error")
			}
		}
	}
}

pub fn handle_server_output(content: &[u8]) -> Result<protocol::GameState, ServerOutputError> {
	let result = ServerMessage::decode(content);

	match result {
		Ok(msg) => {
			if let Some(server_message::Type::Error(err)) = msg.r#type {
				Err(ServerOutputError::ServerError(ErrorCode::try_from(err.code).unwrap_or(ErrorCode::ProtocolError), err.message))
			} else if let Some(server_message::Type::GameState(game_state)) = msg.r#type {
				Ok(game_state)
			} else {
				Err(ServerOutputError::UnknownServerOutput)
			}
		} 
		Err(err) => {
			// Decode failed
			Err(ServerOutputError::DecodeError(err.to_string()))
		}
	}
}
