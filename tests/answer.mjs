import {execFileSync} from 'node:child_process'
/** What the app answers. A refusal is a failure of the command, and its answer, with refused, missing and next, still stands on stdout. */
export const answer=(app,args,options)=>{let s;try{s=execFileSync(app,args,{...options,encoding:'utf8',stdio:['ignore','pipe','pipe']})}catch(e){if(!e.stdout?.includes('"refused"'))throw e;s=e.stdout}return JSON.parse(s)}
