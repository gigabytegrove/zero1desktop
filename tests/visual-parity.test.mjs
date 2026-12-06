import test from "node:test";
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
const html=readFileSync(new URL("../internal/companion/ui/index.html",import.meta.url),"utf8");
const js=readFileSync(new URL("../internal/companion/ui/app.js",import.meta.url),"utf8");
const css=readFileSync(new URL("../internal/companion/ui/app.css",import.meta.url),"utf8");
test("every navigation entry has the first-party outline icon",()=>{
 const buttons=[...html.matchAll(/data-nav="([^"]+)"><span class="nav-symbol z1-icon" data-icon="([^"]+)" aria-hidden="true"><\/span>/g)];
 assert.equal(buttons.length,17);
 for(const [,view,icon] of buttons)assert.ok(css.includes('data-icon="'+icon+'"'),view);
});
test("file icons and dashboard actions use the local icon system",()=>{
 assert.ok(js.includes('iconNode(item.directory?"folder":"file")'));
 assert.ok(js.includes('iconNode(symbol)'));
 assert.doesNotMatch(js,/📁|📄|empty\("[▣▤⌘]/);
 for(const name of ["folder","file","desktop","chevron","warning"])assert.ok(css.includes('data-icon="'+name+'"'));
});
test("dark mode uses the original dark artwork and current appliance palette",()=>{
 assert.ok(html.includes('class="brand-dark" src="/brand-dark.png"'));
 assert.ok(css.includes('.side-brand .brand-dark{display:block}'));
 assert.ok(css.includes('--bg:#f4f6f8'));
 assert.ok(css.includes('--muted:#a8b9ca'));
 assert.doesNotMatch(css,/side-brand img\{filter:/);
});

test("the desktop sidebar uses its own visible product identity",()=>{
 assert.ok(html.includes('<title>Zero1Desktop</title>'));
 assert.ok(html.includes('class="desktop-brand-wordmark">Zero1Desktop</span>'));
 assert.ok(html.includes('class="desktop-brand-mark" aria-hidden="true"'));
 assert.ok(css.includes("width:49px;height:42px;overflow:hidden"));
 assert.doesNotMatch(html,/alt="Zero1Local"|Zero1Local on this computer|Zero1Local Desktop/);
});
