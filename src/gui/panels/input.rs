// footer of the window, with chat + channels [global, room, group] and logs 
use eframe::egui::{Ui, RichText, TextEdit, Key};
use crate::gui::components::{row, chat, label, scroll};
use crate::state::{AppState, ChatMessage};
use crate::palette::{colored, sized, bold, *};

pub fn  draw_input_line(ui: &mut Ui, state: &mut AppState) {
    let response = ui.add(
        TextEdit::singleline(&mut state.input_text).hint_text("Type something here...").desired_width(f32::INFINITY),
    );
    
    let submitted = response.lost_focus() && ui.input(|i| i.key_pressed(Key::Enter));
    if !submitted {
        return;
    }

    let text = state.input_text.trim().to_string();
    state.input_text.clear();
    response.request_focus();
    if text.is_empty() {
        return;
    }

    let channel = state.selected_channel;

    if let Some(conn) = &state.connection {
        eprintln!("{:?}", format!("CHAT {} {}", channel.scope(), text));
        conn.send(&format!("CHAT {} {}", channel.scope(), text));
        return;
    }

    state.push_chat(channel, ChatMessage {
        author: String::new(),
        text: "Not connected".to_string(),
        system: true,
    });
}

pub fn  draw_input(ui: &mut Ui, state: &mut AppState) {
    let text_size = state.settings.text_size;
    let channel = state.selected_channel;

    ui.set_min_height(150.0);
    ui.group(|ui| {
        label(ui, &state.settings, "chat goes here");
        scroll(ui, channel.scope(), &state.chat[channel.index()], 150.0, text_size);
        draw_input_line(ui, state);
    });
}
