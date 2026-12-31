// Lines break between phrases, never inside a word: a run of hiragana stays with the word before it, and a bracket with the word inside it.
export const phrases=(t:string)=>{try{return [...new (Intl as any).Segmenter('ja',{granularity:'word'}).segment(t)].map((x:any)=>x.segment as string).reduce((a:string[],w)=>a.length&&(/^[ぁ-ん、。ー」）]+$/.test(w)||/[「（]$/.test(a.at(-1)!))?[...a.slice(0,-1),a.at(-1)+w]:[...a,w],[])}catch{return[t]}}
// On a wide screen the names stand in narrow labels under a road: a word in katakana and a number with its counter also stay whole.
export const labels=(t:string)=>phrases(t).reduce((a:string[],w)=>a.length&&(/[ァ-ヶー]$/.test(a.at(-1)!)&&/^[ァ-ヶー]/.test(w)||/[0-9]$/.test(a.at(-1)!))?[...a.slice(0,-1),a.at(-1)+w]:[...a,w],[])
