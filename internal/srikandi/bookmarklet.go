package srikandi

import "net/url"

// ConsoleSnippet adalah skrip JavaScript yang dijalankan di tab srikandi.arsip.go.id
// (lewat Bookmarklet atau DevTools Console) untuk mengambil token sesi + parameter akun
// setelah admin login secara normal (Captcha + MFA).
const ConsoleSnippet = `(function(){
var H=location.hostname;
if(!/(^|\.)srikandi\.arsip\.go\.id$/.test(H)){alert('Buka srikandi.arsip.go.id (sudah login), lalu klik bookmark ini lagi.');return;}
if(window.__gosrk){window.__gosrk.el.style.display='block';return;}
var K=['user_id','group_role','organisasi_id','public_organisasi_id'],tok=null,q=null,done=false;
function takeQ(u){try{if(!/\/naskah-dinas\/naskah-masuk\?/.test(u))return;var s=new URL(u,location.href).searchParams,o={};K.forEach(function(k){var v=s.get(k);if(v&&v!=='null')o[k]=v;});if(o.user_id&&o.organisasi_id)q=o;}catch(e){}}
performance.getEntriesByType('resource').forEach(function(e){takeQ(e.name);});
var P=XMLHttpRequest.prototype,oo=P.open,os=P.setRequestHeader;
P.open=function(m,u){takeQ(String(u));return oo.apply(this,arguments);};
P.setRequestHeader=function(k,v){if(/^authorization$/i.test(k)&&/^Bearer\s+\S{20,}/.test(String(v)))tok=String(v).replace(/^Bearer\s+/,'');return os.apply(this,arguments);};
function restore(){P.open=oo;P.setRequestHeader=os;}
var el=document.createElement('div');
el.style.cssText='position:fixed;z-index:2147483647;right:16px;bottom:16px;width:min(420px,calc(100vw - 32px));background:#fff;color:#1f2937;border:1px solid #d1d5db;border-radius:14px;box-shadow:0 12px 40px rgba(0,0,0,.25);font:14px/1.5 system-ui,sans-serif;padding:16px';
document.body.appendChild(el);window.__gosrk={el:el};
function esc(s){return String(s).replace(/[&<>]/g,function(c){return{'&':'&amp;','<':'&lt;','>':'&gt;'}[c];});}
function b64(s){return btoa(unescape(encodeURIComponent(s))).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'');}
function close(){restore();el.remove();delete window.__gosrk;}
function render(){
 if(tok&&q&&!done){done=true;restore();
  var code='SLTSK1.'+b64(JSON.stringify({v:1,t:tok,q:q}));
  el.innerHTML='<b style="font-size:15px">Kode sambung SIPESAT siap</b><p style="margin:6px 0 8px;color:#4b5563">Salin kode ini, lalu tempel di Web Admin SIPESAT &rsaquo; Koneksi SRIKANDI. <b>Jangan bagikan ke orang lain</b>.</p><textarea readonly style="width:100%;height:84px;font:12px monospace;border:1px solid #d1d5db;border-radius:8px;padding:6px;box-sizing:border-box">'+esc(code)+'</textarea><div style="display:flex;gap:8px;margin-top:8px"><button id="gosrk-c" style="flex:1;padding:9px;border:0;border-radius:9px;background:#800020;color:#fff;font-weight:600;cursor:pointer">Salin kode</button><button id="gosrk-x" style="padding:9px 14px;border:1px solid #d1d5db;border-radius:9px;background:#fff;cursor:pointer">Tutup</button></div>';
  var ta=el.querySelector('textarea');
  el.querySelector('#gosrk-c').onclick=function(){var b=this;function ok(){b.textContent='Tersalin \u2713';}if(navigator.clipboard){navigator.clipboard.writeText(code).then(ok,function(){ta.select();document.execCommand('copy');ok();});}else{ta.select();document.execCommand('copy');ok();}};
  el.querySelector('#gosrk-x').onclick=close;return;}
 if(done)return;
 el.innerHTML='<b style="font-size:15px">Menyambungkan ke SIPESAT&hellip;</b><ol style="margin:8px 0 0 18px;padding:0">'+
  '<li>'+(q?'\u2713 Data akun terbaca':'Buka menu <b>Naskah Masuk &rsaquo; Naskah Dinas Masuk</b>')+'</li>'+
  '<li>'+(tok?'\u2713 Sesi login terbaca':'Klik menu tersebut (atau muat ulang daftarnya) agar sesi terbaca')+'</li></ol>'+
  '<button id="gosrk-x" style="margin-top:10px;padding:7px 12px;border:1px solid #d1d5db;border-radius:9px;background:#fff;cursor:pointer">Batal</button>';
 el.querySelector('#gosrk-x').onclick=close;}
render();var iv=setInterval(function(){render();if(done)clearInterval(iv);},600);
setTimeout(function(){if(!done){clearInterval(iv);restore();el.innerHTML='Waktu habis. Klik bookmark lagi, lalu buka menu Naskah Masuk.';setTimeout(close,6000);}},180000);
})();`

// BookmarkletHref mengembalikan nilai href "javascript:..." untuk tombol drag bookmark.
func BookmarkletHref() string {
	return "javascript:" + url.PathEscape(ConsoleSnippet)
}
