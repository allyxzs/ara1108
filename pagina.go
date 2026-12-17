package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1108 — Mindful Eating Support</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4c0519,transparent),radial-gradient(820px 520px at 112% 112%,#500f24,transparent),#17060e;color:#fff1f2}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,241,242,.18);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fecdd3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a060f}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#fda4af;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(300px,460px) 1fr;gap:18px;margin-top:22px}
.grid2{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:18px}
@media(max-width:860px){.grid,.grid2{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,241,242,.15);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.hero{text-align:center}
.ringwrap{position:relative;width:min(300px,80vw);margin:6px auto}
.ringwrap svg{width:100%;height:auto;display:block}
#ring{transition:stroke-dashoffset .5s linear}
.steam{animation:rise 2.6s ease-in-out infinite;opacity:.75}
.steam2{animation-delay:.8s}.steam3{animation-delay:1.6s}
@keyframes rise{0%,100%{transform:translateY(0);opacity:.35}50%{transform:translateY(-7px);opacity:.9}}
.bigtime{font-size:56px;font-weight:800;line-height:1;font-variant-numeric:tabular-nums}
.curstep{color:#fda4af;font-weight:700;margin-top:6px;min-height:22px}
.curdesc{color:#fecdd3;line-height:1.5;min-height:48px}
.controls{display:flex;flex-wrap:wrap;gap:10px;justify-content:center;margin-top:8px}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a060f;cursor:pointer}
.btn.ghost{background:rgba(255,255,255,.09);color:#ffe4e6;border:1px solid rgba(255,241,242,.25)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,241,242,.13);border-radius:20px;padding:16px}
.kpi b{font-size:34px;display:block}.kpi span{color:#fda4af;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.step{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:18px;background:rgba(255,255,255,.05);margin-top:10px;border:1px solid transparent;cursor:pointer;width:100%;color:inherit;font:inherit;text-align:left}
.step.active{border-color:#fb7185;background:rgba(244,63,94,.16);box-shadow:0 0 24px rgba(244,63,94,.35)}
.step.done{opacity:.55}
.step .dur{font-weight:800;color:#fda4af;font-variant-numeric:tabular-nums}
label{display:block;margin-top:14px;color:#fecdd3;font-weight:700}
input[type=number],select{width:100%;margin-top:6px;border-radius:14px;border:1px solid rgba(255,241,242,.25);background:#220812;color:#fff1f2;padding:11px 14px;font:inherit}
input[type=range]{width:100%;accent-color:#f43f5e;margin-top:8px}
.checks{display:flex;flex-wrap:wrap;gap:8px;margin-top:8px}
.checks label{display:inline-flex;gap:7px;align-items:center;margin:0;padding:8px 13px;border-radius:999px;background:rgba(255,255,255,.07);border:1px solid rgba(255,241,242,.18);font-weight:600;cursor:pointer}
.checks input{accent-color:#f43f5e}
ul.plain{list-style:none;padding:0;margin:10px 0}
ul.plain li{padding:9px 12px;border-radius:14px;background:rgba(255,255,255,.05);margin-top:8px;line-height:1.45}
ul.plain li label{display:flex;gap:10px;align-items:flex-start;margin:0;font-weight:500;cursor:pointer}
ul.plain input{accent-color:#f43f5e;margin-top:3px}
.cp{color:#fda4af;font-weight:800;font-variant-numeric:tabular-nums}
.note{color:#fda4af;font-size:14px;line-height:1.55}
.limits{margin-top:18px;border-color:rgba(251,113,133,.5);background:rgba(159,18,57,.18)}
.limits p{line-height:1.6;margin:6px 0 0}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1108</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card hero"><h2 data-i18n="bowlLabel"></h2>
<div class="ringwrap"><svg viewBox="0 0 300 300" role="img" aria-label="Mindful bowl timer">
<defs><linearGradient id="coral" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fb7185"/><stop offset="1" stop-color="#9f1239"/></linearGradient></defs>
<circle cx="150" cy="150" r="132" fill="none" stroke="rgba(255,241,242,.14)" stroke-width="12"/>
<circle id="ring" cx="150" cy="150" r="132" fill="none" stroke="url(#coral)" stroke-width="12" stroke-linecap="round" stroke-dasharray="829.4" stroke-dashoffset="0" transform="rotate(-90 150 150)"/>
<g fill="none" stroke="#fda4af" stroke-width="5" stroke-linecap="round">
<path class="steam" d="M118 96 q-8 -16 0 -30 q8 -14 0 -28"/>
<path class="steam steam2" d="M150 92 q-8 -16 0 -30 q8 -14 0 -28"/>
<path class="steam steam3" d="M182 96 q-8 -16 0 -30 q8 -14 0 -28"/></g>
<path d="M62 138 h176 a88 72 0 0 1 -176 0 z" fill="url(#coral)"/>
<ellipse cx="150" cy="138" rx="88" ry="13" fill="#ffe4e6"/>
<ellipse cx="150" cy="138" rx="66" ry="9" fill="#fda4af"/>
<rect x="118" y="216" width="64" height="10" rx="5" fill="#9f1239"/>
</svg></div>
<div class="bigtime" id="time">--:--</div>
<div class="curstep" id="curstep"></div>
<p class="curdesc" id="curdesc"></p>
<div class="controls">
<button class="btn" id="toggle"></button>
<button class="btn ghost" id="reset" data-i18n="timerReset"></button>
</div></section>
<section class="card"><div class="kpis">
<div class="kpi"><span data-i18n="readiness"></span><b id="k-ready">–</b><span id="k-band"></span></div>
<div class="kpi"><span data-i18n="totalTime"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="stepOf"></span><b id="k-step">–</b></div>
</div>
<h2 data-i18n="stepsTitle"></h2><div id="steps"></div>
<h2 data-i18n="checkpointsTitle"></h2><ul class="plain" id="checkpoints"></ul>
</section>
</div>
<div class="grid2">
<section class="card"><h2 data-i18n="formTitle"></h2><p class="note" data-i18n="formHint"></p>
<label><span data-i18n="minutesLabel"></span><input type="number" id="f-minutes" min="3" max="90" value="20"></label>
<label><span data-i18n="hungerLabel"></span> <strong id="hunger-val">7</strong>/10<input type="range" id="f-hunger" min="1" max="10" value="7"></label>
<label><span data-i18n="stressLabel"></span> <strong id="stress-val">3</strong>/5<input type="range" id="f-stress" min="1" max="5" value="3"></label>
<label><span data-i18n="settingLabel"></span><select id="f-setting">
<option value="home" data-i18n="setting_home"></option><option value="work" data-i18n="setting_work"></option>
<option value="restaurant" data-i18n="setting_restaurant"></option><option value="outdoors" data-i18n="setting_outdoors"></option>
<option value="other" data-i18n="setting_other"></option></select></label>
<label data-i18n="distractionsLabel"></label>
<div class="checks" id="f-distractions">
<label><input type="checkbox" value="phone" checked><span data-i18n="dist_phone"></span></label>
<label><input type="checkbox" value="tv" checked><span data-i18n="dist_tv"></span></label>
<label><input type="checkbox" value="computer"><span data-i18n="dist_computer"></span></label>
<label><input type="checkbox" value="work"><span data-i18n="dist_work"></span></label>
<label><input type="checkbox" value="noise"><span data-i18n="dist_noise"></span></label>
<label><input type="checkbox" value="people"><span data-i18n="dist_people"></span></label>
<label><input type="checkbox" value="notifications"><span data-i18n="dist_notifications"></span></label>
</div>
<button class="btn" id="run" data-i18n="planBtn" style="margin-top:18px"></button>
<p id="msg" class="note"></p></section>
<section class="card"><h2 data-i18n="checklistTitle"></h2><ul class="plain" id="checklist"></ul>
<h2 data-i18n="adjustTitle"></h2><ul class="plain" id="adjustments"></ul></section>
</div>
<section class="card limits"><h2 data-i18n="limitsTitle"></h2><p data-i18n="limits"></p></section>
</div>
<script>
const I18N={
en:{title:"Mindful Eating Support",subtitle:"Practical support for eating with attention: a timed plan of gentle steps, checkpoints and an environment checklist — local and private, on your machine only.",bowlLabel:"The mindful bowl",currentStep:"Current step",timerStart:"Start timer",timerPause:"Pause",timerResume:"Resume",timerReset:"Reset",timerDone:"Meal complete — well done, kindly.",stepOf:"Step",readiness:"Readiness",totalTime:"Total time",stepsTitle:"Timed steps",checkpointsTitle:"Checkpoints",checklistTitle:"Environment checklist",adjustTitle:"Gentle adjustments",formTitle:"Plan your session",formHint:"Tell the agent how this meal looks; it allocates your minutes across the steps. Nothing leaves this machine.",minutesLabel:"Minutes available (3–90)",hungerLabel:"Hunger",stressLabel:"Stress",settingLabel:"Setting",distractionsLabel:"Distractions around you",planBtn:"Build my plan",ok:"Plan updated — the timer follows the new steps.",err:"Could not build the plan. Check the values (minutes 3–90, hunger 1–10, stress 1–5).",limitsTitle:"Honest limits",limits:"This is practical support only. It does not replace a health or nutrition professional, gives no diagnosis, prescribes no diet and sets no calorie targets. If symptoms persist — pain, reflux, appetite changes, distress around food — please see a professional.",minUnit:"min",setting_home:"Home",setting_work:"Work",setting_restaurant:"Restaurant",setting_outdoors:"Outdoors",setting_other:"Other",dist_phone:"Phone",dist_tv:"TV",dist_computer:"Computer",dist_work:"Work messages",dist_noise:"Noise",dist_people:"People around",dist_notifications:"Notifications",step_pause_breathe:"Pause and breathe",step_observe:"Observe the food",step_first_bites:"First bites, slowly",step_midpoint_check:"Mid-meal check-in",step_gratitude_close:"Close with gratitude",desc_pause_breathe:"Utensils down. Three slow breaths before the first bite.",desc_observe:"Colors, aroma, temperature, texture — notice before tasting.",desc_first_bites:"Small bites, chew fully, utensils down between bites.",desc_midpoint_check:"How full do you feel? Adjust the pace, not the judgment.",desc_gratitude_close:"Notice what you enjoyed; thank whoever prepared it.",chk_sit:"Sit down to eat, even briefly",chk_water:"Keep a glass of water nearby",chk_plate:"Serve on a plate instead of eating from the package",chk_phone:"Phone face down or in another room",chk_tv:"TV off, or paused until you finish",chk_computer:"Close the laptop lid while you eat",chk_work:"Work messages wait until after the meal",chk_noise:"Soften the noise — close a door or window",chk_people:"Tell people nearby you are taking a quiet few minutes",chk_notifications:"Silence notifications for the meal",adj_high_stress:"Stress is high — the breathing pause is longer; let the first minutes just settle you.",adj_very_hungry:"Very hungry — first bites get extra time so the pace can slow down safely.",adj_low_hunger:"Barely hungry — observing gets extra time; notice whether you want to eat now or wait.",adj_short_time:"Short on time — one focus only: utensils down between bites.",adj_long_time:"Plenty of time — let pauses between bites stretch naturally.",adj_many_distractions:"Several distractions — clearing even one of them already helps.",adj_balanced:"Balanced session — follow the steps as they are, kindly.",band_ready:"ready",band_gentle_adjust:"gentle adjustments help",band_slow_down:"slow down first",cp_pause_breathe:"Utensils down; three slow breaths.",cp_observe:"Notice the food before tasting.",cp_first_bites:"Small bites, utensils down between them.",cp_halfway:"Halfway — fullness from 1 to 10?",cp_midpoint_check:"Check hunger and satisfaction calmly.",cp_gratitude_close:"Close with gratitude."},
pt:{title:"Apoio de Alimentação Consciente",subtitle:"Suporte prático para comer com atenção: um plano cronometrado de passos gentis, checkpoints e checklist do ambiente — local e privado, só na sua máquina.",bowlLabel:"A tigela consciente",currentStep:"Passo atual",timerStart:"Iniciar timer",timerPause:"Pausar",timerResume:"Continuar",timerReset:"Reiniciar",timerDone:"Refeição completa — muito bem, com gentileza.",stepOf:"Passo",readiness:"Prontidão",totalTime:"Tempo total",stepsTitle:"Passos cronometrados",checkpointsTitle:"Checkpoints",checklistTitle:"Checklist do ambiente",adjustTitle:"Ajustes gentis",formTitle:"Planeje sua sessão",formHint:"Conte como está esta refeição; o agente distribui seus minutos entre os passos. Nada sai desta máquina.",minutesLabel:"Minutos disponíveis (3–90)",hungerLabel:"Fome",stressLabel:"Estresse",settingLabel:"Ambiente",distractionsLabel:"Distrações ao redor",planBtn:"Montar meu plano",ok:"Plano atualizado — o timer segue os novos passos.",err:"Não foi possível montar o plano. Confira os valores (minutos 3–90, fome 1–10, estresse 1–5).",limitsTitle:"Limites honestos",limits:"Isto é só apoio prático. Não substitui profissional de saúde ou nutrição, não dá diagnóstico, não prescreve dieta e não define metas calóricas. Se sintomas persistirem — dor, refluxo, mudanças de apetite, sofrimento com a comida — procure um profissional.",minUnit:"min",setting_home:"Casa",setting_work:"Trabalho",setting_restaurant:"Restaurante",setting_outdoors:"Ao ar livre",setting_other:"Outro",dist_phone:"Celular",dist_tv:"TV",dist_computer:"Computador",dist_work:"Mensagens de trabalho",dist_noise:"Ruído",dist_people:"Pessoas ao redor",dist_notifications:"Notificações",step_pause_breathe:"Pausar e respirar",step_observe:"Observar a comida",step_first_bites:"Primeiros bocados, devagar",step_midpoint_check:"Checagem no meio da refeição",step_gratitude_close:"Finalizar com gratidão",desc_pause_breathe:"Talheres apoiados. Três respirações lentas antes do primeiro bocado.",desc_observe:"Cores, aroma, temperatura, textura — note antes de provar.",desc_first_bites:"Bocados pequenos, mastigue bem, talheres apoiados entre bocados.",desc_midpoint_check:"Quanta saciedade você sente? Ajuste o ritmo, não o julgamento.",desc_gratitude_close:"Note o que você apreciou; agradeça a quem preparou.",chk_sit:"Sente-se para comer, mesmo que por pouco tempo",chk_water:"Deixe um copo de água por perto",chk_plate:"Sirva num prato em vez de comer da embalagem",chk_phone:"Celular virado para baixo ou em outro cômodo",chk_tv:"TV desligada, ou pausada até terminar",chk_computer:"Feche a tampa do notebook enquanto come",chk_work:"Mensagens de trabalho esperam até depois da refeição",chk_noise:"Suavize o ruído — feche uma porta ou janela",chk_people:"Avise quem está perto que você vai tirar uns minutos tranquilos",chk_notifications:"Silencie as notificações durante a refeição",adj_high_stress:"Estresse alto — a pausa de respiração é mais longa; deixe os primeiros minutos só acalmarem.",adj_very_hungry:"Muita fome — os primeiros bocados ganham tempo extra para o ritmo desacelerar com segurança.",adj_low_hunger:"Pouca fome — observar ganha tempo extra; note se quer comer agora ou esperar.",adj_short_time:"Pouco tempo — um foco só: talheres apoiados entre bocados.",adj_long_time:"Tempo de sobra — deixe as pausas entre bocados se alongarem naturalmente.",adj_many_distractions:"Várias distrações — eliminar uma delas já ajuda.",adj_balanced:"Sessão equilibrada — siga os passos como estão, com gentileza.",band_ready:"pronto(a)",band_gentle_adjust:"ajustes gentis ajudam",band_slow_down:"desacelere primeiro",cp_pause_breathe:"Talheres apoiados; três respirações lentas.",cp_observe:"Note a comida antes de provar.",cp_first_bites:"Bocados pequenos, talheres apoiados entre eles.",cp_halfway:"Na metade — saciedade de 1 a 10?",cp_midpoint_check:"Confira fome e satisfação com calma.",cp_gratitude_close:"Finalize com gratidão."},
es:{title:"Apoyo de Alimentación Consciente",subtitle:"Apoyo práctico para comer con atención: un plan cronometrado de pasos amables, puntos de control y lista del entorno — local y privado, solo en tu máquina.",bowlLabel:"El cuenco consciente",currentStep:"Paso actual",timerStart:"Iniciar temporizador",timerPause:"Pausar",timerResume:"Continuar",timerReset:"Reiniciar",timerDone:"Comida completa — muy bien, con amabilidad.",stepOf:"Paso",readiness:"Disposición",totalTime:"Tiempo total",stepsTitle:"Pasos cronometrados",checkpointsTitle:"Puntos de control",checklistTitle:"Lista del entorno",adjustTitle:"Ajustes amables",formTitle:"Planifica tu sesión",formHint:"Cuenta cómo es esta comida; el agente reparte tus minutos entre los pasos. Nada sale de esta máquina.",minutesLabel:"Minutos disponibles (3–90)",hungerLabel:"Hambre",stressLabel:"Estrés",settingLabel:"Entorno",distractionsLabel:"Distracciones a tu alrededor",planBtn:"Crear mi plan",ok:"Plan actualizado — el temporizador sigue los nuevos pasos.",err:"No se pudo crear el plan. Revisa los valores (minutos 3–90, hambre 1–10, estrés 1–5).",limitsTitle:"Límites honestos",limits:"Esto es solo apoyo práctico. No sustituye a un profesional de salud o nutrición, no da diagnóstico, no prescribe dieta y no fija metas calóricas. Si los síntomas persisten — dolor, reflujo, cambios de apetito, malestar con la comida — acude a un profesional.",minUnit:"min",setting_home:"Casa",setting_work:"Trabajo",setting_restaurant:"Restaurante",setting_outdoors:"Al aire libre",setting_other:"Otro",dist_phone:"Teléfono",dist_tv:"TV",dist_computer:"Computadora",dist_work:"Mensajes de trabajo",dist_noise:"Ruido",dist_people:"Gente alrededor",dist_notifications:"Notificaciones",step_pause_breathe:"Pausar y respirar",step_observe:"Observar la comida",step_first_bites:"Primeros bocados, despacio",step_midpoint_check:"Revisión a mitad de la comida",step_gratitude_close:"Cerrar con gratitud",desc_pause_breathe:"Cubiertos apoyados. Tres respiraciones lentas antes del primer bocado.",desc_observe:"Colores, aroma, temperatura, textura — nota antes de probar.",desc_first_bites:"Bocados pequeños, mastica bien, cubiertos apoyados entre bocados.",desc_midpoint_check:"¿Cuánta saciedad sientes? Ajusta el ritmo, no el juicio.",desc_gratitude_close:"Nota lo que disfrutaste; agradece a quien lo preparó.",chk_sit:"Siéntate a comer, aunque sea poco tiempo",chk_water:"Ten un vaso de agua cerca",chk_plate:"Sirve en un plato en vez de comer del envase",chk_phone:"Teléfono boca abajo o en otra habitación",chk_tv:"TV apagada, o en pausa hasta terminar",chk_computer:"Cierra la tapa del portátil mientras comes",chk_work:"Los mensajes de trabajo esperan hasta después de comer",chk_noise:"Suaviza el ruido — cierra una puerta o ventana",chk_people:"Avisa a quienes están cerca de que tomarás unos minutos tranquilos",chk_notifications:"Silencia las notificaciones durante la comida",adj_high_stress:"Estrés alto — la pausa de respiración es más larga; deja que los primeros minutos solo te calmen.",adj_very_hungry:"Mucha hambre — los primeros bocados ganan tiempo extra para bajar el ritmo con seguridad.",adj_low_hunger:"Poca hambre — observar gana tiempo extra; nota si quieres comer ahora o esperar.",adj_short_time:"Poco tiempo — un solo foco: cubiertos apoyados entre bocados.",adj_long_time:"Tiempo de sobra — deja que las pausas entre bocados se alarguen naturalmente.",adj_many_distractions:"Varias distracciones — eliminar una ya ayuda.",adj_balanced:"Sesión equilibrada — sigue los pasos tal cual, con amabilidad.",band_ready:"listo(a)",band_gentle_adjust:"los ajustes amables ayudan",band_slow_down:"desacelera primero",cp_pause_breathe:"Cubiertos apoyados; tres respiraciones lentas.",cp_observe:"Nota la comida antes de probar.",cp_first_bites:"Bocados pequeños, cubiertos apoyados entre ellos.",cp_halfway:"A mitad — ¿saciedad de 1 a 10?",cp_midpoint_check:"Revisa hambre y satisfacción con calma.",cp_gratitude_close:"Cierra con gratitud."}};
let lang=localStorage.getItem("ara1108-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,cur=0,remaining=0,running=false,timer=null,started=false;
function mmss(s){return Math.floor(s/60)+":"+String(s%60).padStart(2,"0");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function setStep(i){cur=i;remaining=data.steps[i].seconds;started=false;render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-ready").textContent=d.readiness+"/100";
 document.getElementById("k-band").textContent=t["band_"+d.readinessBand];
 document.getElementById("k-total").textContent=d.session.minutesAvailable+" "+t.minUnit;
 document.getElementById("k-step").textContent=(cur+1)+" / "+d.steps.length;
 const st=d.steps[cur];
 document.getElementById("time").textContent=mmss(remaining);
 document.getElementById("curstep").textContent=t.currentStep+": "+t["step_"+st.id];
 document.getElementById("curdesc").textContent=t["desc_"+st.id];
 const frac=st.seconds?remaining/st.seconds:0;
 document.getElementById("ring").style.strokeDashoffset=(829.4*(1-frac)).toFixed(1);
 document.getElementById("toggle").textContent=running?t.timerPause:(started?t.timerResume:t.timerStart);
 document.getElementById("steps").innerHTML=d.steps.map((s,i)=>'<button class="step'+(i===cur?" active":"")+(i<cur?" done":"")+'" data-step="'+i+'"><span>'+(i+1)+". "+t["step_"+s.id]+"</span><span class=\"dur\">"+mmss(s.startSecond)+"–"+mmss(s.endSecond)+" · "+mmss(s.seconds)+"</span></button>").join("");
 document.querySelectorAll("[data-step]").forEach(b=>b.onclick=()=>{stop();setStep(parseInt(b.dataset.step));});
 document.getElementById("checkpoints").innerHTML=d.checkpoints.map(c=>'<li><span class="cp">'+mmss(c.atSecond)+"</span> "+t[c.prompt]+"</li>").join("");
 document.getElementById("checklist").innerHTML=d.checklist.map(c=>'<li><label><input type="checkbox"><span>'+t[c.code]+"</span></label></li>").join("");
 document.getElementById("adjustments").innerHTML=d.adjustments.map(a=>"<li>"+t[a]+"</li>").join("");}
function stop(){running=false;if(timer){clearInterval(timer);timer=null;}}
function tick(){if(remaining>0){remaining--;render();return;}
 if(cur<data.steps.length-1){cur++;remaining=data.steps[cur].seconds;render();}
 else{stop();started=false;document.getElementById("curdesc").textContent=I18N[lang].timerDone;render();document.getElementById("curdesc").textContent=I18N[lang].timerDone;}}
document.getElementById("toggle").onclick=()=>{if(!data)return;
 if(running){stop();render();return;}
 running=true;started=true;timer=setInterval(tick,1000);render();};
document.getElementById("reset").onclick=()=>{if(!data)return;stop();setStep(0);};
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1108-lang",lang);apply();});
document.getElementById("f-hunger").oninput=e=>document.getElementById("hunger-val").textContent=e.target.value;
document.getElementById("f-stress").oninput=e=>document.getElementById("stress-val").textContent=e.target.value;
document.getElementById("run").onclick=async()=>{
 const body={minutesAvailable:parseInt(document.getElementById("f-minutes").value),
  hunger:parseInt(document.getElementById("f-hunger").value),
  stress:parseInt(document.getElementById("f-stress").value),
  setting:document.getElementById("f-setting").value,
  distractions:Array.from(document.querySelectorAll("#f-distractions input:checked")).map(i=>i.value)};
 try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  if(!r.ok)throw 0; data=await r.json(); stop(); cur=0; remaining=data.steps[0].seconds; started=false; render();
  document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;cur=0;remaining=d.steps[0].seconds;apply();});
apply();
</script></body></html>`
