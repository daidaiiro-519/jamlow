// A stored value in a few words, for the tables of the data's structure.
const LONG=54
const object=(v:unknown):v is object=>!!v&&typeof v==='object'
export function told(v:unknown,type=''):string{
 if(v===undefined||v===''||Array.isArray(v)&&!v.length)return'値なし'
 if(typeof v==='number'&&type.startsWith('日時'))return v?new Date(v).toLocaleString('ja-JP',{dateStyle:'medium',timeStyle:'short'}):'値なし'
 if(typeof v==='string')return v.startsWith('data:')?'画像':v.trimStart().startsWith('<')?'HTML':v.length>LONG?v.slice(0,LONG-1)+'…':v
 if(Array.isArray(v))return object(v[0])?`${v.length}件`:v.slice(0,4).join('、')+(v.length>4?` ほか${v.length-4}件`:'')
 return object(v)?`${Object.keys(v).length}種類の値`:String(v)
}
