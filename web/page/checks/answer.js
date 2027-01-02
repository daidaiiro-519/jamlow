// What the app answers. A refusal is a failure of the command, and its answer, with refused, missing and next, still stands on stdout.
// What it put into files for db_write_files stands again among the writes, in the order they are sent.
const{execFileSync}=require('child_process'),{readFileSync}=require('fs');
const whole=r=>r.calls?{...r,writes:[...r.calls.flat().map(({file_path,...w})=>({...w,data:JSON.parse(readFileSync(file_path,'utf8'))})),...r.writes??[]]}:r;
module.exports=(app,args,options)=>{let s;try{s=execFileSync(app,args,{...options,encoding:'utf8',stdio:['ignore','pipe','pipe']})}catch(e){if(!e.stdout?.includes('"refused"'))throw e;s=e.stdout}return whole(JSON.parse(s))};
