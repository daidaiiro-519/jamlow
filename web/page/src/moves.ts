import {css} from './dino'
/** The movements of the character, put on the page once, whichever picture of it comes first. */
export function moving(){if(document.getElementById('dino-css'))return;const e=document.createElement('style');e.id='dino-css';e.textContent=css;document.head.append(e)}
