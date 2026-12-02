// Theme-agnostic CSS. Every colour comes from the custom properties set by the theme.
export const STYLES = String.raw`
*{margin:0;padding:0;box-sizing:border-box}
html,body{height:100%}
body{font-family:var(--font);background:var(--bg);color:var(--text);overflow:hidden;-webkit-text-size-adjust:100%;-webkit-tap-highlight-color:transparent;font-variant-numeric:tabular-nums;line-height:1.35}
:root{--pad:clamp(18px,4.5vw,64px);--nav-space:calc(56px + env(safe-area-inset-bottom,0px));--ease:cubic-bezier(.2,.8,.2,1)}

.deck{position:relative;width:100%;height:100vh;height:100dvh;overflow:hidden}
.slide{position:absolute;inset:0;display:none;flex-direction:column;align-items:center;background:var(--bg);
  padding:max(var(--pad),env(safe-area-inset-top,0px)) max(var(--pad),env(safe-area-inset-right,0px)) calc(var(--pad) + var(--nav-space)) max(var(--pad),env(safe-area-inset-left,0px));
  overflow-x:hidden;overflow-y:auto;overscroll-behavior:contain;-webkit-overflow-scrolling:touch}
.slide.active{display:flex;animation:enter .5s var(--ease)}
/* centred when it fits, scrolls from the top when it doesn't — never clipped */
.slide>:first-child{margin-top:auto}
.slide>:last-child{margin-bottom:auto}
@keyframes enter{from{opacity:0;transform:translateY(12px)}to{opacity:1;transform:none}}

h1,h2{font-family:var(--font-heading);letter-spacing:-.02em;text-wrap:balance}
h2{font-size:clamp(1.5rem,3.2vw + .6rem,3rem);line-height:1.15;text-align:center;max-width:22ch;margin-bottom:clamp(1rem,4vh,2.75rem);flex-shrink:0}
.content{width:100%;max-width:1100px;display:flex;flex-direction:column;gap:clamp(.75rem,2.5vh,1.5rem)}
.slide.chart .content{flex:1 1 auto;max-height:640px;min-height:min-content}
.center{text-align:center}
.muted{color:var(--muted)}
.lead{font-size:clamp(1.05rem,1.6vw + .5rem,1.5rem);color:var(--muted);text-wrap:balance}
.fact{font-size:clamp(1rem,1.2vw + .55rem,1.35rem);color:var(--muted);text-align:center;text-wrap:balance}
.facts{display:flex;flex-direction:column;gap:.35rem}

/* hero */
.hero{background:var(--hero-bg);color:var(--hero-text);text-align:center}
.hero-inner{display:flex;flex-direction:column;align-items:center;gap:clamp(.4rem,1.5vh,1rem)}
.pill{display:inline-block;padding:.45em 1.1em;border-radius:999px;font-size:clamp(.8rem,1vw + .45rem,1.05rem);font-weight:600;letter-spacing:.06em;text-transform:uppercase;border:1.5px solid currentColor;opacity:.85}
.hero-title{font-size:clamp(2rem,6vw,4.75rem);line-height:1.05;max-width:18ch;overflow-wrap:anywhere;margin-top:clamp(.25rem,2vh,1rem)}
.hero-line{font-size:clamp(1.1rem,2vw + .5rem,1.9rem);opacity:.8;max-width:30ch;text-wrap:balance}
.hero-number{font-size:clamp(3.5rem,min(17vw,26vh),11rem);font-weight:800;line-height:1;letter-spacing:-.04em;color:var(--hero-accent);white-space:nowrap}
.logo{position:absolute;top:max(var(--pad),env(safe-area-inset-top,0px));left:max(var(--pad),env(safe-area-inset-left,0px));height:clamp(28px,5vh,48px);width:auto;margin:0!important}
.outro .confetti{font-size:clamp(3rem,min(10vw,14vh),5.5rem);line-height:1}
.made{margin-top:clamp(1rem,4vh,2.5rem);font-size:.85rem;opacity:.55;letter-spacing:.04em}

/* tiles */
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,210px),1fr));gap:clamp(.6rem,1.6vw,1.25rem)}
.tiles.two{grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr))}
.tile{background:var(--surface);border:1px solid var(--border);border-radius:var(--radius);padding:clamp(1rem,2.4vw,1.75rem);display:flex;flex-direction:column;gap:.35rem;min-width:0}
.tile.wide{grid-column:1/-1}
.tile.accent{background:var(--accent);color:var(--accent-text);border-color:transparent;text-align:center;align-items:center}
.tile-value{font-size:clamp(1.9rem,3.6vw + .5rem,3.4rem);font-weight:750;line-height:1.05;letter-spacing:-.03em;overflow-wrap:anywhere}
.tile.big .tile-value{font-size:clamp(2.2rem,4.5vw + .5rem,4rem)}
.tile .tile-value.text{font-size:clamp(1.6rem,2.8vw + .5rem,2.8rem);overflow-wrap:normal}
.tile.plus .tile-value{color:#16a34a}
.tile.minus .tile-value{color:#dc2626}
.tile-label{font-size:clamp(.9rem,.6vw + .6rem,1.1rem);color:var(--muted)}
.tile.accent .tile-label{color:inherit;opacity:.8}
.tile-sub{font-size:clamp(.85rem,.5vw + .6rem,1rem);color:var(--muted);margin-top:auto;padding-top:.35rem}
.quote{font-size:clamp(1.1rem,1.4vw + .6rem,1.6rem);font-weight:600;line-height:1.3;overflow-wrap:anywhere}

/* animated growth */
.grow-x{transform-origin:left center;transform:scaleX(0);transition:transform .9s var(--ease) .1s}
.grow-y{transform-origin:center bottom;transform:scaleY(0);transition:transform .9s var(--ease) .1s}
.slide.active .grow-x{transform:scaleX(var(--v,1))}
.slide.active .grow-y{transform:scaleY(var(--v,1))}
.seg.grow-x{transform:scaleX(0)}
.slide.active .seg.grow-x{transform:scaleX(1)}

/* monthly columns */
.columns{flex:1;display:grid;grid-template-columns:repeat(12,1fr);gap:clamp(3px,1vw,14px);min-height:220px;align-items:stretch}
.col{display:flex;flex-direction:column;align-items:center;gap:.4rem;min-width:0}
.col-track{flex:1;width:100%;display:flex;align-items:flex-end}
.col-bar{width:100%;height:100%;background:color-mix(in srgb,var(--accent) 35%,var(--surface));border-radius:calc(var(--radius)/3) calc(var(--radius)/3) 4px 4px}
.col.peak .col-bar{background:var(--accent)}
.col-value{font-size:clamp(.6rem,.7vw + .35rem,.95rem);color:var(--muted);white-space:nowrap}
.col.peak .col-value{color:var(--text);font-weight:700}
.col-label{font-size:clamp(.62rem,.7vw + .35rem,.95rem);color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:clip;max-width:100%}

/* heatmap */
.heatmap{width:min(100%,calc((100vh - 16rem) * 3.4));width:min(100%,calc((100dvh - 16rem) * 3.4));min-width:min(100%,520px);margin-inline:auto;display:grid;grid-template-columns:auto repeat(24,1fr);gap:clamp(2px,.35vw,5px);align-items:center}
.hm-h{font-size:clamp(.55rem,.5vw + .3rem,.8rem);color:var(--muted);text-align:left}
.hm-wd{font-size:clamp(.65rem,.6vw + .4rem,.95rem);color:var(--muted);padding-right:.5rem;white-space:nowrap}
.hm-cell{aspect-ratio:1;border-radius:min(6px,25%);background:var(--accent);opacity:calc(.1 + var(--v) * .9)}
.hm-cell.zero{background:var(--surface);opacity:1;outline:1px solid var(--border);outline-offset:-1px}

/* horizontal bars */
.hbars{display:flex;flex-direction:column;gap:clamp(.3rem,1vh,.6rem)}
.hbar{display:grid;grid-template-columns:minmax(5rem,13rem) 1fr auto;align-items:center;gap:clamp(.5rem,1.4vw,1rem)}
.hbar-label{font-size:clamp(.85rem,.6vw + .55rem,1.05rem);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:right}
.hbar-track{height:clamp(14px,2.2vh,24px);background:var(--surface);border-radius:999px;overflow:hidden}
.hbar-fill{height:100%;background:color-mix(in srgb,var(--accent) 55%,var(--surface));border-radius:999px}
.hbar.first .hbar-fill{background:var(--accent)}
.hbar-value{font-size:clamp(.85rem,.6vw + .55rem,1.05rem);font-weight:650;min-width:3ch;text-align:right}

/* chips / words */
.chips,.words{display:flex;flex-wrap:wrap;justify-content:center;gap:clamp(.35rem,1vw,.7rem)}
.chip{background:var(--surface);border:1px solid var(--border);padding:.45em 1em;border-radius:999px;font-size:clamp(.9rem,.6vw + .6rem,1.1rem)}
.words{font-size:clamp(.85rem,.9vw + .45rem,1.2rem);align-items:center}
.word{display:inline-flex;align-items:baseline;gap:.4em;padding:.35em .85em;border-radius:999px;background:var(--surface);border:1px solid var(--border);white-space:nowrap;max-width:100%;font-weight:600}
.word small{font-size:.6em;color:var(--muted);font-weight:500}
.word.hot{background:var(--accent);color:var(--accent-text);border-color:transparent}
.word.hot small{color:inherit;opacity:.75}

/* files */
.files{list-style:none;display:flex;flex-direction:column;gap:clamp(.35rem,1vh,.6rem)}
.file{display:grid;grid-template-columns:auto 1fr auto;align-items:center;gap:clamp(.6rem,1.5vw,1.1rem);background:var(--surface);border:1px solid var(--border);border-radius:calc(var(--radius)*.75);padding:clamp(.6rem,1.4vw,1rem) clamp(.8rem,1.8vw,1.25rem)}
.file-rank{font-weight:750;color:var(--accent);min-width:1.5ch;text-align:right}
.file-path{min-width:0;overflow-wrap:anywhere;font-size:clamp(.82rem,.7vw + .5rem,1.1rem);line-height:1.3}
.file-dir{color:var(--muted)}
.file-base{font-weight:650}
.file-count{color:var(--muted);font-size:clamp(.78rem,.5vw + .5rem,.95rem);white-space:nowrap}

/* languages */
.stack{display:flex;height:clamp(28px,6vh,56px);border-radius:var(--radius);overflow:hidden;gap:3px}
.seg{min-width:4px;transform-origin:left center}
.legend{list-style:none;display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,220px),1fr));gap:.6rem 1.5rem}
.legend li{display:flex;align-items:center;gap:.6rem;font-size:clamp(.95rem,.6vw + .6rem,1.2rem)}
.dot{width:.85em;height:.85em;border-radius:50%;flex-shrink:0}
.lg-name{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.lg-val{color:var(--muted);font-weight:600}

/* navigation */
.progress{position:fixed;top:0;left:0;right:0;height:3px;z-index:20;background:transparent}
.progress-bar{height:100%;width:0;background:var(--accent);transition:width .4s var(--ease)}
.nav{position:fixed;left:0;right:0;margin:0 auto;width:fit-content;bottom:calc(clamp(10px,2.5vh,24px) + env(safe-area-inset-bottom,0px));z-index:20;display:flex;align-items:center;gap:.4rem;padding:.3rem .45rem;border-radius:999px;background:color-mix(in srgb,var(--bg) 70%,transparent);border:1px solid color-mix(in srgb,var(--border) 70%,transparent);backdrop-filter:blur(10px);-webkit-backdrop-filter:blur(10px);max-width:calc(100vw - 24px)}
.dots{display:flex;gap:6px;align-items:center;justify-content:center}
.dot-btn{width:8px;height:8px;border-radius:999px;border:0;background:var(--muted);opacity:.45;cursor:pointer;transition:all .3s var(--ease);position:relative;padding:0}
.dot-btn::after{content:'';position:absolute;inset:-8px -4px}
.dot-btn.active{width:22px;opacity:1;background:var(--accent)}
.nav-btn{width:34px;height:34px;border-radius:50%;border:0;background:transparent;color:var(--text);font-size:1.5rem;line-height:1;cursor:pointer;display:grid;place-items:center;opacity:.7;font-family:inherit}
.nav-btn:hover{opacity:1;background:var(--surface)}
.nav-btn:disabled{opacity:.2;cursor:default;background:transparent}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px}

/* small screens */
@media (max-width:640px){
  .hbar{grid-template-columns:minmax(4rem,7.5rem) 1fr auto}
  .tiles{grid-template-columns:repeat(2,minmax(0,1fr))}
  .tiles.two{grid-template-columns:1fr}
  .tiles>.tile:last-child:nth-child(odd){grid-column:1/-1}
  .dots{gap:5px}
  .tile.accent{padding:1rem .75rem}
  .file{grid-template-columns:auto 1fr}
  .file-count{grid-column:2}
  .columns{min-height:260px}
  .col-value{writing-mode:vertical-rl;transform:rotate(180deg)}
  .nav-btn{display:none}
  .dot-btn{width:7px;height:7px}
  .dot-btn.active{width:16px}
}
@media (max-height:520px) and (orientation:landscape){
  h2{margin-bottom:.75rem}
  .columns{min-height:200px}
}
@media (prefers-reduced-motion:reduce){
  *{animation:none!important;transition:none!important}
}

/* print → one slide per page (use "Save as PDF") */
@media print{
  @page{size:1280px 720px;margin:0}
  html,body{height:auto;overflow:visible}
  body{-webkit-print-color-adjust:exact;print-color-adjust:exact}
  .deck{height:auto;overflow:visible}
  .slide{display:flex!important;position:relative;width:1280px;height:720px;overflow:hidden;break-after:page;animation:none}
  .grow-x,.grow-y,.seg.grow-x{transform:none!important;transition:none}
  .grow-x{transform:scaleX(var(--v,1))!important}
  .grow-y{transform:scaleY(var(--v,1))!important}
  .seg.grow-x{transform:none!important}
  .nav,.progress{display:none}
}
`;
