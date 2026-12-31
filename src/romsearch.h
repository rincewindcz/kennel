#pragma once
#include "app.h"
#include "settings.h"
#include "osk.h"
#include <algorithm>

class RomSearch final : public Screen {
    Keyboard kb;
    bool typing = true;
    int pos = 0;
    std::string query;
    struct Game { int id; std::string name, file; };
    std::vector<Game> games;
    std::vector<int> hits;

    static std::string fold(const std::string& s) {
        std::string out;
        for (unsigned char c : s) {
            if (c >= 'A' && c <= 'Z') c += 32;
            if ((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c >= 128) out += c;
        }
        return out;
    }
    void filter() {
        pos = 0;
        hits.clear();
        auto q = fold(query);
        if (q.empty()) return;
        std::vector<int> partial, files;
        for (const auto& g : games) {
            auto i = g.name.find(q);
            if (i == 0) hits.push_back(g.id);
            else if (i != std::string::npos) partial.push_back(g.id);
            else if (g.file.find(q) != std::string::npos) files.push_back(g.id);
        }
        hits.insert(hits.end(), partial.begin(), partial.end());
        hits.insert(hits.end(), files.begin(), files.end());
    }
public:
    RomSearch() {
        // Index only visible entries. Never search arbitrary command arguments.
        const auto& entries = app.catalog.entries;
        for (int i = 0; i < (int)entries.size(); ++i) {
            const auto& e = entries[i];
            if (e.hidden || app.stats.isHidden(e.id)) continue;
            if (std::find(settings.hidden.begin(), settings.hidden.end(), e.category) != settings.hidden.end())
                continue;
            std::string file = fold(e.name);
            if (!e.path.empty()) file += " " + fold(e.path.substr(e.path.rfind('/') + 1));
            games.push_back({i, fold(e.title), std::move(file)});
        }
    }

    std::string title() const override { return "Search library"; }
    std::vector<Hint> hints() const override {
        if (typing) return {{Key::Confirm, "Type"}, {Key::Back, "Delete"}, {Key::X, "Space"}, {Key::Start, "Results"}, {Key::Y, "Close"}};
        return {{Key::Confirm, "Play"}, {Key::Back, "Edit"}, {Key::L1, "Prev page"}, {Key::R1, "Next page"}, {Key::Y, "Close"}};
    }
    void input(const KeyEvent& ev) override {
        if (ev.key == Key::Y || ev.key == Key::L3) { close(); return; }
        if (typing) {
            auto r = kb.input(ev);
            using A = Keyboard::Action;
            if (r.action == A::Enter) { if (!hits.empty()) typing = false; return; }
            if (r.action == A::Backspace) {
                if (query.empty()) { close(); return; }
                auto n = query.size()-1;
                while (n && (query[n]&0xc0) == 0x80) --n;
                query.resize(n);
            } else if (r.action == A::Text && query.size() < 48) query += r.text;
            else return;
            filter();
            return;
        }
        switch (ev.key) {
            case Key::Back: case Key::Start: typing = true; return;
            case Key::Up: --pos; break;
            case Key::Down: ++pos; break;
            case Key::L1: case Key::Left: pos -= page(); break;
            case Key::R1: case Key::Right: pos += page(); break;
            case Key::Confirm: app.launch(app.catalog.entries[hits[pos]]); return;
            default: return;
        }
        pos = std::clamp(pos, 0,(int)hits.size()-1);
    }
    int page() const { return std::max(1, int((gfx.H-134-(typing ? kb.height() : 0))/32)); }
    void draw() override {
        float w = gfx.W;
        gfx.round({14, 39, w-28, 42}, 10, theme::panelHi);
        gfx.stroke({14, 39, w-28, 42}, 10, 1.5f, typing ? theme::good : theme::line);
        gfx.text(Font::Bold, query.empty() ? "Title or filename" : query+(typing ? "_":""), 26, 48,
                 query.empty() ? theme::dim : theme::text, w-165);
        gfx.text(Font::SmallBold, std::to_string(hits.empty() ? 0 : pos+1)+" / "+std::to_string(hits.size()), w-26, 51, theme::dim, 110, Align::Right);
        if (hits.empty()) gfx.text(Font::Body, fold(query).empty() ? "Type a few letters to search the library":"No matches", w/2, 125, theme::dim, w-30, Align::Center);
        int count = page(), first = std::clamp(pos-count/2, 0, std::max(0,(int)hits.size()-count));
        for (int i = first;i<std::min(first+count,(int)hits.size());++i) {
            auto& e = app.catalog.entries[hits[i]];
            float y = 89+32*(i-first);
            bool active=!typing && i == pos;
            if (active) gfx.round({14, y, w-28, 31}, 7, theme::good);
            gfx.text(Font::SmallBold, e.name.empty() ? e.title : e.name, 24, y+6, active ? theme::bgBottom : theme::text, w-211);
            gfx.text(Font::Small, e.category, w-24, y+6, active ? theme::bgBottom : theme::dim, 150, Align::Right);
        }
        if (typing) kb.draw({10, gfx.H-42-kb.height(), w-20, kb.height()});
    }
};
