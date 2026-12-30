<script lang="ts">
 // One icon for each status; it takes the colour of the text beside it.
 let {name}:{name:string}=$props()
 const lines:{[n:string]:string}={'案の作成待ち':'M5 19l1-4L16 5l3 3L9 18zM14 7l3 3','採用待ち':'M4 5h6v14H4zM14 5h6v14h-6zM16 12l1 1.500 2-3','実装待ち':'M12 3.500a8.500 8.500 0 1 0 .01 0M12 7.500V12l3 2','実装中':'M8 7l-5 5 5 5M16 7l5 5-5 5M13.500 5l-3 14','受け入れ待ち':'M6 5h12v15H6zM9.500 3.500h5V6.500h-5zM9 13l2.200 2.200L15.200 11','取り込み済み':'M5 4v9a4 4 0 0 0 4 4h10M15 13l4 4-4 4','取り下げ':'M4 7h16v4H4zM6 11v9h12v-9M10 14.500h4','履歴':'M4.500 9A8.500 8.500 0 1 1 3.500 13M4 4.500V9.500H9M12 8V12.500l3 2','無効':'M12 3.500a8.500 8.500 0 1 0 .01 0M6.500 6.500l11 11','完了':'M12 3a9 9 0 1 0 .01 0M8 12.300l2.800 2.800L16 9.500'}
</script>
<svg viewBox="0 0 24 24" aria-hidden="true"><path d={lines[name]} fill="none" stroke="currentColor" stroke-width="2.200" stroke-linecap="round" stroke-linejoin="round"/></svg>
<style>svg{width:1.35em;height:1.35em;vertical-align:-.3em;flex:none}</style>
