use serde::{Deserialize, Serialize};
use serde_json::{from_str, to_string_pretty};
use std::fs::{read_to_string, write};
use eframe::egui::Context;
use crate::network::{Connection, NetEvent};

#[derive(Default, PartialEq, Clone, Copy)]
pub enum    Scene {
    #[default]
    Menu,
    Game,
    Quit,
    Settings,
    Lobby,
}

const   MIN_SCALE: f32 = 0.5;
const   MAX_SCALE: f32 = 2.0;
const   SETTINGS_PATH: &str = "settings.json";

#[derive(Serialize, Deserialize, Clone, Copy, PartialEq)]
pub enum    ThemeKind {
    Dark,
    Light,
}

#[derive(Default, Clone, Copy, PartialEq, Eq)]
pub enum    Channel {
    #[default]
    Global,
    Room,
    Group,
}

impl    Channel {
    pub fn  from_scope(scope: &str) -> Option<Self> {
        match scope {
            "GLOBAL" => Some(Self::Global),
            "ROOM" => Some(Self::Room),
            "GROUP" => Some(Self::Group),
            _ => None,
        }
    }

    pub fn  scope(self) -> &'static str {
        match self {
            Self::Global => "GLOBAL",
            Self::Room => "ROOM",
            Self::Group => "GROUP",
        }
    }

    pub fn  index(self) -> usize {
        self as usize
    }
}

#[derive(Default)]
pub struct  ChatMessage {
    pub author: String,
    pub text: String,
    pub system: bool,
}

const   MAX_CHAT: usize = 500;

#[derive(Serialize, Deserialize, Clone)]
#[serde(default)]
pub struct  Settings {
    pub theme: ThemeKind,
    pub text_size: f32,
    pub button_w: f32,
    pub button_h: f32,
    pub slider_length: f32,
}

impl    Default for Settings {
    fn  default() -> Self {
        //defaults
        Self {
            theme: ThemeKind::Dark,
            text_size: 1.0,
            button_w: 1.0,
            button_h: 1.0,
            slider_length: 1.0,
        }
    }
}

impl    Settings {
    pub fn  sanitize(&mut self) {
        //checks whether the values are within the range MIN_SCALE to MAX_SCALE
        let d = Settings::default();
        for (v, fallback) in [
            (&mut self.text_size, d.text_size),
            (&mut self.button_w, d.button_w),
            (&mut self.button_h, d.button_h),
        ] {
            *v = if v.is_finite() { v.clamp(MIN_SCALE, MAX_SCALE) } else { fallback };
        }
    }

    pub fn  load() -> Self {
        //loads settings.json, if settings.json doesnt exist or is faulty, default
        let mut s: Settings = read_to_string(SETTINGS_PATH)
            .ok()
            .and_then(|txt| from_str(&txt).ok())
            .unwrap_or_default();
        s.sanitize();
        s
    }

    pub fn  save(&self) {
        //saves current settings to settings.json
        if let Ok(txt) = to_string_pretty(self) {
            let _ = write(SETTINGS_PATH, txt);
        }
    }
}

pub struct  PlayerStats {
    pub max_hp: i32,
    pub hp: i32,
    pub atk: i32,
    pub def: i32,
    pub spd: i32,
    pub bal: i32,
}

impl Default for PlayerStats {
    fn  default() -> Self {
        Self {
            max_hp: 100,
            hp: 100,
            atk: 1,
            def: 1,
            spd: 1,
            bal: 100,
        }
    }
}

#[derive(Default)]
pub struct  AppState {
    pub scene: Scene,
    pub previous_scene: Option<Scene>,

    pub stats: PlayerStats,
    pub username: String,
    
    pub connected: bool,
    pub connecting: bool,
    pub show_connect: bool,
    pub connection: Option<Connection>,
    pub connect_error: Option<String>,
    pub host: String,
    pub port: String,

    pub channel: Channel,
    pub selected_channel: Channel,

    pub global: Vec<ChatMessage>,
    pub room: Vec<ChatMessage>,
    pub group: Vec<ChatMessage>,

    pub input_text: String,
    pub chat: [Vec<ChatMessage>; 3],
    pub unread: [bool; 3],
    pub logs: Vec<String>,
    pub settings: Settings,
}

impl    AppState {
    pub fn  go_to(&mut self, scene: Scene) {
        if scene != self.scene {
            self.previous_scene = Some(self.scene);
            self.scene = scene;
        }
    }

    pub fn  go_back(&mut self) {
        if let Some(prev) = self.previous_scene.take() {
            self.scene = prev;
        }
    }

    pub fn  poll_network(&mut self) {
        let mut events = Vec::new();
        if let Some(conn) = &self.connection {
            while let Some(event) = conn.try_recv() {
                events.push(event);
            }
        }

        let mut accepted = false;
        let mut rejected: Option<String> = None;
        let mut closed: Option<String> = None;

        for event in events {
            match event {
                NetEvent::Connected => {}
                NetEvent::Closed(reason) => {
                    closed = Some(reason);
                    break;
                }
                NetEvent::Line(line) => {
                    eprintln!("recv: {line}");
                    if let Some(rest) = line.strip_prefix("EVT ") {
                        let mut parts = rest.splitn(4, ' ');
                        if let (Some(scope), Some("CHAT"), Some(user), Some(text)) =
                            (parts.next(), parts.next(), parts.next(), parts.next())
                        {
                            if let Some(channel) = Channel::from_scope(scope) {
                                self.push_chat(channel, ChatMessage {
                                    author: user.to_string(),
                                    text: text.to_string(),
                                    system: false,
                                });
                                continue;
                            }
                        }
                        self.logs.push(line);
                    } else if line.starts_with("OK hello") {
                        if let Some(conn) = &self.connection {
                            conn.send(&format!("CONNECT {}", self.username));
                        }
                    } else if self.connecting && line.starts_with("OK") {
                        accepted = true;
                    } else if self.connecting && line.starts_with("ERR") {
                        rejected = Some(line);
                    } else {
                        self.logs.push(line);
                    }
                }
            }
        }

        if accepted {
            self.connecting = false;
            self.connect_error = None;
            self.go_to(Scene::Game);
        } else if let Some(err) = rejected.or(closed) {
            self.connection = None;
            self.connecting = false;
            self.connect_error = Some(err);
            if self.scene == Scene::Game {
                self.go_to(Scene::Menu);
            }
        }
    }

    pub fn  push_chat(&mut self, channel: Channel, message: ChatMessage) {
        let i       = channel.index();
        let list    = &mut self.chat[i];

        list.push(message);
        if list.len() > MAX_CHAT {
            list.drain(..list.len() - MAX_CHAT);
        }

        if channel != self.selected_channel {
            self.unread[i] = true;
        }
    }
}
