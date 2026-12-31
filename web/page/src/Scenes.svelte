<script lang="ts">
 // 今のプロダクト: what can be done with the product today. The scenes of use stand on the hills; a press shows what can be done there, step by step, on the screens as they are now.
 // The screens are pictures: the real thing is one press away. A press on a part of a picture asks for a change of that part.
 import {untrack} from 'svelte'
 import Art from './Art.svelte'
 import Dino from './Dino.svelte'
 import Seg from './Seg.svelte'
 import {app,calm} from './state.svelte'
 import {lookAgain,screenAt,wish} from './screens.svelte'
 import {newestOf,placeName,spotsOf,type Able,type Place,type Scene,type View} from './scenes'
 let {scenes,url=''}:{scenes:Scene[];url?:string}=$props()
 const newest=$derived(newestOf(scenes)),total=$derived(scenes.reduce((n,s)=>n+s.list.length,0)),land=$derived(spotsOf(scenes.length))
 untrack(lookAgain)
 // The newest is shown first.
 let id=$state(''),step=$state(0),view=$state<View>(app.wide?'pc':'mobile'),play=$state(true)
 let pin=$state<Place>(),text=$state(''),busy=$state(false),problem=$state(''),sent=$state<{said:string;place:Place}[]>([]),told=$state<string>()
 const all=$derived(scenes.flatMap(s=>s.list)),able=$derived(all.find(a=>a.id===id)??newest!),g=$derived(scenes.findIndex(s=>s.list.includes(able))),list=$derived(scenes[g].list),n=$derived(list.indexOf(able))
 const at=$derived(able.steps[Math.min(step,able.steps.length-1)]),withScreens=$derived(able.steps.some(s=>s.screen)),read=$derived(at?.screen?screenAt(at.screen):undefined),shown=$derived(read==='unread'?undefined:read),has=$derived((['mobile','pc'] as View[]).filter(v=>shown?.[v])),v=$derived(has.includes(view)?view:has[0]),src=$derived(v&&shown![v])
 const pins=$derived([...sent.filter(s=>s.place.screen===at?.screen&&s.place.view===v).map(s=>s.place),...(pin?[pin]:[])])
 const clear=()=>{pin=undefined;text='';problem='';told=undefined}
 const open=(a:Able)=>{id=a.id;step=0;play=true;clear()}
 const goto=(i:number)=>{play=false;step=i;clear()}
 // The steps go by once. Where the device asks for less motion they all stand there at once.
 $effect(()=>{const a=able;if(!play||calm()||step>=a.steps.length-1)return;const t=setTimeout(()=>step++,withScreens?1800:900);return()=>clearTimeout(t)})
 function press(e:MouseEvent){const b=(e.currentTarget as HTMLElement).getBoundingClientRect(),part=(p:number,from:number,size:number)=>Math.round(Math.max(0,Math.min(1,(p-from)/size))*100);play=false;told=undefined;problem=''
  // The wish stays with what was pressed, whatever is accepted meanwhile.
  id=able.id
  // A press on a key has no place of its own.
  pin={item:able.id,step:at.name,screen:at.screen!,view:v!,...(e.detail?{x:part(e.clientX,b.left,b.width),y:part(e.clientY,b.top,b.height)}:{x:50,y:50})}}
 const focus=(e:HTMLTextAreaElement)=>{e.focus({preventScroll:true});e.closest('.form')!.scrollIntoView({block:'nearest',behavior:calm()?'auto':'smooth'})}
 async function send(e:MouseEvent){const said=text.trim();if(!said||!pin||busy)return;const place=pin;busy=true;const r=await wish(said,place,able.says,e.currentTarget as Element);busy=false;if(problem=r.bad)return;sent.push({said,place});clear();told=r.unsent?'要望を保存しました。Claudeには未送信です':'Claudeが案を作り、バックログに追加します'}
</script>
<!-- Nothing else can be pressed while a wish is on its way, so that what was typed is still there if it fails. -->
<section class="scenes" inert={busy}><h2>今のプロダクト <small>できること {total}件</small></h2>
<div class="land" style:height="{land.height}px"><svg viewBox="0 0 360 {land.height}" preserveAspectRatio="none" aria-hidden="true"><path d="M0 {land.height*.36}Q80 {land.height*.24} 180 {land.height*.33}T360 {land.height*.28}V{land.height}H0Z" fill="var(--sand)"/><path d="M0 {land.height*.72}Q90 {land.height*.6} 190 {land.height*.69}T360 {land.height*.64}V{land.height}H0Z" fill="var(--hill)"/><path class="road" d={land.road} vector-effect="non-scaling-stroke"/></svg>
 {#each scenes as s,i}{@const p=land.spots[i]}<button class="spot" class:new={!!newest&&s.list.includes(newest)} aria-pressed={i===g} style:left="{p.x}%" style:top="{p.y}px" onclick={()=>{if(i!==g)open(s.list[0])}}><i><Art kind={s.art}/><em>{s.list.length}<span class="sr">件</span></em></i><span>{s.name}</span></button>{/each}
 <div class="walk" style:left="calc({land.spots[g].x}% + {land.spots[g].side} * min(56px,16.5%))" style:top="{land.spots[g].y+12}px"><Dino s={3}/></div></div>
<div class="able" data-able={able.id}>{#if able===newest}<b class="mark">最新</b>{/if}<h3>{able.says}</h3>
 <div class="both">{#if withScreens}<div>{#if has.length>1}<div class="turn"><Seg name="devices" label="画面の種類の切り替え" items={['モバイル','PC']} at={v==='pc'?1:0} turn={i=>{view=i?'pc':'mobile';clear()}}/></div>{/if}
  <div class="device" class:pc={(v??view)==='pc'}><p aria-hidden="true"><i></i><i></i><i></i></p>{#if src}<button class="screen" onclick={press}><img {src} alt="「{at.name}」の画面。気になる部分を押すと、要望を送れます"/>{#each pins as p}<i class="pin" style:left="{p.x}%" style:top="{p.y}%"></i>{/each}</button>{:else}<div class="none" role="status">{#if read==='unread'}画像を読み込めませんでした<button onclick={lookAgain}>もう一度読み込む</button>{:else if shown===undefined}<Dino s={0}/>読み込み中{:else}この画面の画像は、次の検証で保存されます{/if}</div>{/if}</div>
  <div class="tell" aria-live="polite">{#if pin}<div class="form"><label for="scene-wish">この部分への要望</label><textarea id="scene-wish" rows="2" bind:value={text} {@attach focus} disabled={busy}></textarea>{#if problem}<p class="bad" role="alert">{problem}</p>{/if}<div><button onclick={clear} disabled={busy}>取り消す</button><button class="main" onclick={send} disabled={busy||!text.trim()}>{busy?'送信中':'送信'}</button></div></div>{:else if told!==undefined}<div class="got"><b>要望を受け付けました</b><p>{sent.at(-1)!.said}</p><small>{placeName(sent.at(-1)!.place,able.says)}</small><p>{told}</p></div>{:else if src}<p class="hint">画面の気になる部分を押すと、要望を送れます</p>{/if}</div></div>{/if}
 {#if able.steps.length}<ol>{#each able.steps as s,i}<li class:on={withScreens?i===step:i<=step||calm()}>{#if withScreens}<button aria-current={i===step?'step':undefined} onclick={()=>goto(i)}><b>{s.name}</b>{#if s.sub}<small>{s.sub}</small>{/if}</button>{:else}<div><b>{s.name}</b>{#if s.sub}<small>{s.sub}</small>{/if}</div>{/if}</li>{/each}</ol>{:else}<div class="art"><Art kind={able.art}/></div>{/if}</div>
 {#if list.length>1}<div class="next"><button onclick={()=>open(list[(n-1+list.length)%list.length])}>前へ</button><span>{n+1} / {list.length}</span><button onclick={()=>open(list[(n+1)%list.length])}>次へ</button></div>{/if}</div>
{#if /^https:\/\//.test(url)}<a class="real" href={url} target="_blank" rel="noopener">プロダクトを開く</a>{/if}</section>
<style>
 .scenes{margin:12px 0 0}h2{display:flex;align-items:baseline;gap:8px;margin:0 0 8px;font-size:var(--size-head);color:var(--main)}h2 small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .sr{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
 .land{position:relative;container-type:inline-size;border-radius:18px 18px 0 0;overflow:hidden;background:var(--sky)}.land>svg{position:absolute;inset:0;width:100%;height:100%}.road{fill:none;stroke:var(--white);stroke-width:12;stroke-linecap:round}
 .spot{--icon:64px;position:absolute;width:92px;margin-left:-46px;min-height:0;padding:0!important;border:0!important;background:none!important;color:var(--main);font-size:var(--size-text);line-height:1.3;text-align:center}
 .spot>i{position:relative;display:grid;place-items:center;width:var(--icon);height:60px;box-sizing:border-box;margin:0 auto 3px;border:3px solid var(--white);border-radius:20px;background:var(--white)}.spot :global(svg){width:46px}.spot[aria-pressed=true]{box-shadow:none;outline:0}.spot:focus-visible>i{outline:3px solid var(--ink);outline-offset:2px}.spot.new>i{border-color:var(--notice)}.spot[aria-pressed=true]>i{border-color:var(--main)}
 .spot em{position:absolute;left:-9px;top:-9px;min-width:26px;box-sizing:border-box;padding:0 6px;border-radius:13px;background:var(--main);color:var(--white);font:700 var(--size-small)/24px sans-serif}.spot>span{display:inline-block;padding:1px 8px;border-radius:10px;background:var(--glass)}
 .walk{--dino:56px;position:absolute;width:var(--dino);margin-left:calc(var(--dino) / -2);pointer-events:none;transition:left .7s ease-in-out,top .7s ease-in-out}@container (max-width:345px){.spot{--icon:56px}.walk{--dino:42px}}
 .able{container-type:inline-size;padding:14px;border:1px solid var(--line);border-top:0;border-radius:0 0 18px 18px;background:var(--white)}.mark{display:inline-block;margin-bottom:4px;padding:0 10px;border-radius:10px;background:var(--notice);color:var(--white)!important;font:700 var(--size-small)/1.8 sans-serif}h3{margin:0;font-size:var(--size-title);line-height:1.5;color:var(--main);word-break:auto-phrase;overflow-wrap:anywhere}
 .turn{max-width:260px;margin:10px auto 0}
 .device{box-sizing:border-box;width:100%;max-width:244px;margin:12px auto 0;border:6px solid var(--area);border-radius:28px;background:var(--area);overflow:hidden}.device>p{display:flex;justify-content:center;margin:0;padding:5px 0 8px}.device>p i{width:52px;height:5px;border-radius:3px;background:var(--off)}.device>p i+i{display:none}
 .device.pc{max-width:680px;border-width:4px;border-radius:16px}.pc>p{justify-content:flex-start;gap:6px;padding:5px 8px 8px}.pc>p i,.pc>p i+i{display:block;width:9px;height:9px;border-radius:50%;background:var(--hill)}.pc>p i+i{background:var(--gold)}.pc>p i+i+i{background:var(--mascot-orange)}
 .screen{position:relative;display:block;width:100%;min-height:0;padding:0!important;border:0!important;border-radius:0 0 20px 20px!important;overflow:hidden;background:var(--white);cursor:pointer}.pc .screen{border-radius:0 0 11px 11px!important}.screen img{display:block;width:100%;height:auto}
 .pin{position:absolute;box-sizing:border-box;width:26px;height:26px;margin:-26px 0 0;border-radius:50% 50% 50% 4px;background:var(--notice);border:3px solid var(--white);pointer-events:none}
 .none{display:grid;place-content:center;justify-items:center;gap:8px;aspect-ratio:390/844;padding:14px;background:var(--canvas);border-radius:0 0 20px 20px;color:var(--sub);font-size:var(--size-text);text-align:center}.pc .none{aspect-ratio:1280/800;border-radius:0 0 11px 11px}
 .tell{margin:10px 0 0;font-size:var(--size-text);line-height:1.6}.tell p{margin:0}.hint{color:var(--sub);text-align:center;word-break:auto-phrase;text-wrap:balance}.got{padding:10px 14px;border-radius:14px;background:var(--mint)}.got b{color:var(--main)}.got p{overflow-wrap:anywhere}.got small{display:block;font-size:var(--size-small);color:var(--sub)}
 .form{padding:12px;border:2px solid var(--notice);border-radius:16px}label{font-weight:700}textarea{display:block;box-sizing:border-box;width:100%;margin:6px 0 10px;padding:8px 10px;border:1px solid var(--outline);border-radius:10px;background:var(--white);color:var(--ink);font:inherit;font-size:var(--size-body)}.form>div{display:flex;gap:8px}.form button{flex:1}.form .main{background:var(--main);color:var(--white)}.bad{margin:0 0 10px!important;color:var(--notice-ink)}
 ol{display:grid;gap:10px;margin:12px 0 0;padding:0;list-style:none}li{position:relative;border-radius:14px;background:var(--canvas);transition:background .3s}li.on{background:var(--sky)}li>*{display:block;box-sizing:border-box;width:100%;min-height:46px;padding:8px 12px 8px 52px!important;border:0!important;background:none!important;text-align:left;font-size:var(--size-text);line-height:1.4;font-weight:400;color:var(--ink)}li>div{display:grid;align-content:center}li b{display:block;color:var(--main)}li small{display:block;font-size:var(--size-small);color:var(--sub)}
 li:before{content:'';position:absolute;left:14px;top:calc(50% - 10px);box-sizing:border-box;width:20px;height:20px;border:3px solid var(--main);border-radius:50%;background:var(--white)}li.on:before{background:var(--main)}li+li:after{content:'';position:absolute;left:22px;bottom:calc(50% + 10px);height:calc(100% - 10px);width:4px;background:var(--main)}
 @container (min-width:760px){.both:has(.device){display:grid;grid-template-columns:minmax(0,680px) minmax(240px,1fr);gap:0 24px;align-items:start}}
 .art{width:104px;margin:14px auto 0}.next{display:flex;justify-content:space-between;align-items:center;gap:8px;margin-top:16px;font-size:var(--size-text)}.next button{min-width:88px;font-size:var(--size-text)}
 .real{display:grid;place-items:center;min-height:46px;margin-top:12px;border:1px solid var(--outline);border-radius:22px;background:var(--white);color:var(--main);font-weight:700;font-size:var(--size-body);text-decoration:none}
 @media(prefers-reduced-motion:reduce){.walk{transition:none}}
</style>
