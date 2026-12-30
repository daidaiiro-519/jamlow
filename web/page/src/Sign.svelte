<script lang="ts">
 // A condition of the goal as a signboard on the hills; the board takes the colour of how far it has got.
 let {icon,level}:{icon?:string;level:'good'|'part'|'none'}=$props()
</script>
<svg class={level} viewBox="0 0 120 76" aria-hidden="true"><path d="M0 58Q34 44 66 54T120 48V76H0Z" fill="var(--sand)"/><path d="M0 68Q40 56 74 64T120 60V76H0Z" fill="var(--hill)"/><path d="M60 50V69" stroke="var(--wood)" stroke-width="6" stroke-linecap="round"/><rect x="36" y="9" width="48" height="42" rx="11"/><path class="ic" transform="translate(39 9) scale(.875)" d={icon??'M14 24h20'}/></svg>
<style>
 svg{display:block;width:100%;background:var(--active);margin-bottom:3px}rect{fill:var(--white);stroke:var(--main);stroke-width:3}.ic{fill:none;stroke:var(--main);stroke-width:3.400;stroke-linecap:round;stroke-linejoin:round}.part rect{fill:var(--sand)}.good rect{fill:var(--main);stroke:var(--main)}.good .ic{stroke:var(--white)}
</style>
