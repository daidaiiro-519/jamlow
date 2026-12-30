import type {Version} from './format'
declare const __COMMIT__:string
declare const __CHANGES__:Version[]
/** What this page was built from: the version of the plugin that holds it, or a commit (build.mjs). */
export const commit=typeof __COMMIT__==='string'?__COMMIT__:'開発中'
/** What changed in each version up to this page's own, the newest first (CHANGELOG.md). */
export const changes:Version[]=typeof __CHANGES__==='object'?__CHANGES__:[]
export const versioned=/^\d+\.\d+\.\d+$/.test(commit)
/** The version in use. A page built from the repository holds what its newest entry says. */
export const used=versioned?commit:changes[0]?.version??''
const size=(v:string)=>v.split('.').reduce((n,x)=>n*1000+ +x,0)
export const later=(a:string,b:string)=>size(a)>size(b)
