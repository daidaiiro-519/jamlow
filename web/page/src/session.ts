// The session: who of the six takes a work, and the words for it. Which works there are and where each stands comes from the rules (rules.ts, Facts.works).
import {reasonOf} from './doing'
import type {Act} from './statuses'
import type {Situation,Work} from './rules'
export type {Work}
export type Member='dig'|'jam'|'mix'|'flow'|'live'|'tune'
/** `watch` stands without the instrument and looks at the one who speaks. */
export type Look='play'|'hold'|'watch'|'rest'|'sad'
export type Person={name:string;role:string;part:string;means:string;plays:string;is:string;stuck:string}
export const members:Record<Member,Person>={
 dig:{name:'ディゴ',role:'Dig',part:'要望の確認',means:'課題と中身を深く知る',plays:'ウッドベース',is:'おっとりした聞き上手。質問で話す',stuck:'黙って、もう一度調べる'},
 jam:{name:'ジャム',role:'Jam',part:'案の作成',means:'仲間とAIで、即興で創る',plays:'ギター',is:'思いつきを、すぐ口にする',stuck:'別の案を、もう1つ出す'},
 mix:{name:'ミック',role:'Mix',part:'案の比較',means:'案を比べて整理し、決める',plays:'ピアノ',is:'丁寧で、いつも落ち着いている',stuck:'表に並べて、整理し直す'},
 flow:{name:'フロウ',role:'Flow',part:'実装',means:'夢中になれる時間',plays:'ドラム',is:'言葉は短い。夢中になると止まらない',stuck:'小さく動かして、確かめる'},
 live:{name:'リブ',role:'Live',part:'検証',means:'届けて、反応を見る',plays:'ボーカル',is:'世話焼きで、使う人の味方',stuck:'最初から、使い直してみる'},
 tune:{name:'チュン',role:'Tune',part:'作り方',means:'作り方を見直す',plays:'サックス',is:'物静かで、細かいズレを見逃さない',stuck:'1つ前に戻って、見比べる'}}
export const ids=Object.keys(members) as Member[]
/** What the button of each turn says. */
export const does:Record<NonNullable<Situation['turn']>,string>={採用:'案を確認',受け入れ:'結果を確認',操作:'操作を確認',達成の判断:'ゴールを確認'}
export const count=(l:Work[],act:Act)=>l.filter(w=>w.act===act).length
/** One line of a work among those of the others: who has it, how far it is, and why it is like that. What waits for the person says only what they have to do. */
export const lineOf=(w:Work,now:number,mark='')=>w.act==='you'?w.for!:[members[w.who].name,mark,w.status,reasonOf(w.task===w.status?{...w,task:''}:w,now)].filter(Boolean).join('・')
/** The page's title is the name of the product, or 「Jamlow」 until somebody gives it another one. */
export const sessionName=()=>document.title.replace(/の?\s*[（(]?検証環境[）)]?/,'').replace(/(.)の?\s*Jamlow\s*$/,'$1').trim()||'Jamlow'
