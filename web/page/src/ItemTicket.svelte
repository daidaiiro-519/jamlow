<script lang="ts">
 // An item in any list but the backlog: the same ticket as on home, with its status where home has it in the heading.
 import Ticket from './Ticket.svelte'
 import {app} from './state.svelte'
 let {id,title,state,...rest}:{id:string;title:string;state:string;line?:string;tag?:string;bad?:boolean;open?:boolean;onclick?:()=>void}=$props()
 const over=$derived(['取り込み済み','取り下げ','無効'].includes(state)?state:'')
</script>
<Ticket {id} {title} work={state==='完了'||over?undefined:app.works.find(w=>w.id===id)} {over} {...rest}/>
