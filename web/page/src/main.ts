import {mount} from 'svelte'
import './design.css'
import './stage.css'
import './wide.css'
import {arrive} from './start'
import {listen} from './device'
import App from './App.svelte'
listen()
arrive().then(ok=>{if(ok)mount(App,{target:document.getElementById('app')!})})
