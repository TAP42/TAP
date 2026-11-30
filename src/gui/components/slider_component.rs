use eframe::egui::{Ui, Response, WidgetText, Slider, SliderClamping, ScrollArea};
use std::ops::RangeInclusive;
use crate::palette::{colored, sized, bold, *};
use crate::state::ChatMessage;

pub fn  slider(ui: &mut Ui, value: &mut f32, range: impl Into<RangeInclusive<f32>>) -> Response {
    ui.add(Slider::new(value, range)
    .clamping(SliderClamping::Always)
    .step_by(0.05))
}

pub fn  scroll(ui: &mut Ui, id: &str, messages: &[ChatMessage], height: f32, text_size: f32) {
    ScrollArea::vertical()
        .id_salt(id)
        .max_height(height)
        .auto_shrink([false, false])
        .stick_to_bottom(true)
        .show(ui, |ui| {
            for msg in messages {
                ui.horizontal_wrapped(|ui| {
                    if msg.system {
                        let dim = ui.visuals().weak_text_color();
                        ui.label(colored(sized(msg.text.as_str(), text_size), dim));
                    } else {
                        ui.label(colored(sized(bold(msg.author.as_str()), text_size), GREEN));
                        ui.label(sized(msg.text.as_str(), text_size));
                    }
                });
            }
        });
}
