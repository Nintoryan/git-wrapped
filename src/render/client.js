// Tiny in-page script: navigation (keys, swipe, dots, hash) and the count-up.
export const CLIENT_JS = String.raw`(function(){
var meta=JSON.parse(document.getElementById('gw-meta').textContent);
var slides=[].slice.call(document.querySelectorAll('.slide'));
var dotsEl=document.querySelector('.dots');
var bar=document.querySelector('.progress-bar');
var prev=document.querySelector('.nav-btn.prev');
var next=document.querySelector('.nav-btn.next');
var reduce=window.matchMedia&&matchMedia('(prefers-reduced-motion: reduce)').matches;
var cur=-1;
var dots=slides.map(function(s,i){
  var b=document.createElement('button');
  b.type='button';b.className='dot-btn';
  b.setAttribute('aria-label',meta.slide+' '+(i+1));
  b.addEventListener('click',function(){go(i)});
  dotsEl.appendChild(b);return b;
});
function countUp(el){
  var target=+el.getAttribute('data-count');if(!target||reduce)return;
  var fmt=new Intl.NumberFormat(document.documentElement.lang);
  var t0=null,dur=1400;
  function step(ts){if(!t0)t0=ts;var p=Math.min(1,(ts-t0)/dur);var e=1-Math.pow(1-p,3);
    el.textContent=fmt.format(Math.round(target*e));if(p<1)requestAnimationFrame(step);}
  requestAnimationFrame(step);
}
function go(i,fromHash){
  i=Math.max(0,Math.min(slides.length-1,i));
  if(i===cur)return;
  if(cur>=0){slides[cur].classList.remove('active');dots[cur].classList.remove('active');dots[cur].removeAttribute('aria-current');}
  cur=i;
  var s=slides[cur];
  s.classList.add('active');s.scrollTop=0;
  dots[cur].classList.add('active');dots[cur].setAttribute('aria-current','step');
  bar.style.width=((cur+1)/slides.length*100)+'%';
  prev.disabled=cur===0;next.disabled=cur===slides.length-1;
  var n=s.querySelector('[data-count]');if(n)countUp(n);
  if(!fromHash)history.replaceState(null,'',cur?'#'+(cur+1):location.pathname+location.search);
}
prev.addEventListener('click',function(){go(cur-1)});
next.addEventListener('click',function(){go(cur+1)});
document.addEventListener('keydown',function(e){
  if(e.altKey||e.ctrlKey||e.metaKey)return;
  var k=e.key;
  if(k==='ArrowRight'||k==='PageDown'||(k===' '&&!e.shiftKey)){e.preventDefault();go(cur+1)}
  else if(k==='ArrowLeft'||k==='PageUp'||(k===' '&&e.shiftKey)){e.preventDefault();go(cur-1)}
  else if(k==='Home'){go(0)}else if(k==='End'){go(slides.length-1)}
  else if(k==='f'&&document.documentElement.requestFullscreen){document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen()}
});
var sx=null,sy=null;
document.addEventListener('touchstart',function(e){sx=e.touches[0].clientX;sy=e.touches[0].clientY},{passive:true});
document.addEventListener('touchend',function(e){
  if(sx===null)return;var dx=e.changedTouches[0].clientX-sx,dy=e.changedTouches[0].clientY-sy;sx=sy=null;
  if(Math.abs(dx)>50&&Math.abs(dx)>Math.abs(dy)*1.5)go(cur+(dx<0?1:-1));
},{passive:true});
function fromHash(){var n=parseInt(location.hash.slice(1),10);go(isNaN(n)?0:n-1,true)}
window.addEventListener('hashchange',fromHash);
fromHash();
})();`;
