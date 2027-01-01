<script lang="ts">
 // The name and the picture of the person in the session. Each press is kept at once; a picture from GitHub is fetched by Claude in its next work, since the page itself reaches no other place.
 import {app} from './state.svelte'
 import {askIcon,keepMe,small,type Me,type Use} from './person'
 let {close}:{close:()=>void}=$props()
 const use=$derived<Use>(app.me?.use??'drawing'),now=$derived<Me>({...app.me,use,at:0})
 let bad=$state(''),busy=$state(false),file=$state<HTMLInputElement>()
 const UNKEPT='保存できませんでした。もう一度押してください。'
 /** Shown at once, and taken back where it can't be kept. */
 async function put(change:Partial<Me>){const was=app.me,next={...$state.snapshot(now) as Me,...change,at:Date.now()};if(!next.name)delete next.name;bad='';busy=true;app.me=next;if(!await keepMe(next)){app.me=was;bad=UNKEPT}busy=false}
 async function ask(on:boolean){const was=app.asked;if(!on&&!was)return;const a=on?{asked:Date.now()}:undefined;app.asked=a;if(!await askIcon(a)){app.asked=was;bad=UNKEPT}}
 async function github(){bad='';if(now.github)await put({use:'github'});if(!bad)await ask(true)}
 async function photo(e:Event){bad='';const el=e.currentTarget as HTMLInputElement,f=el.files?.[0];el.value='';if(!f)return
  let s:string;try{s=await small(f)}catch{bad='画像を読めません。別の写真を選んでください。';return}
  await put({use:'photo',photo:s});if(!bad)await ask(false)}
 async function drawing(){bad='';await put({use:'drawing'});if(!bad)await ask(false)}
 const rename=(e:Event)=>{const name=(e.currentTarget as HTMLInputElement).value.trim().slice(0,12);if(name!==(app.me?.name??''))put({name})}
</script>
<section class="myself" aria-label="あなたの名前とアイコン">
 <label>表示する名前<input maxlength="12" placeholder="あなた" value={app.me?.name??''} onchange={rename}></label>
 <h2>アイコン</h2>
 <div class="ways" role="group" aria-label="アイコン"><button aria-pressed={use==='github'} disabled={busy} onclick={github}>GitHubのアイコン</button><button aria-pressed={use==='photo'} disabled={busy} onclick={()=>file?.click()}>写真を選ぶ</button><button aria-pressed={use==='drawing'} disabled={busy} onclick={drawing}>イラスト</button></div>
 <input type="file" accept="image/*" hidden bind:this={file} onchange={photo}>
 {#if app.asked?.why}<p class="warn" role="status">GitHubのアイコンを取得できませんでした。{app.asked.why}</p>{:else if app.asked}<p role="status">GitHubのアイコンは、次の作業で取得</p>{/if}
 {#if bad}<p class="warn" role="alert">{bad}</p>{/if}
 <button class="quiet" onclick={close}>閉じる</button>
</section>

<style>
 .myself{display:grid;gap:10px;max-width:560px;margin:12px auto 0;padding:14px;border:1px solid var(--line);border-radius:16px;background:var(--white);box-sizing:border-box}
 label,h2{margin:0;font-size:var(--size-text);font-weight:700;color:var(--ink)}label input{box-sizing:border-box;display:block;width:100%;margin-top:4px;padding:10px 12px;border:1px solid var(--outline);border-radius:12px;font:inherit;font-weight:400;font-size:var(--size-head);color:var(--ink);background:var(--white)}input:focus-visible,button:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
 .ways{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:8px}.ways button{min-height:44px;padding:0 10px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);font:700 var(--size-text)/1.4 sans-serif;cursor:pointer}.ways [aria-pressed=true]{background:var(--main);color:var(--white)}
 p{margin:0;font-size:var(--size-text);line-height:1.55;color:var(--sub)}.warn{color:var(--notice-ink);font-weight:700}
</style>
