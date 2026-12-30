// The parts for a 完成イメージ, as elements that are written like any other HTML. format.mjs makes assets/parts.html of the plugin from this and from the styles beside it;
// the page puts that file in front of every picture, and Claude opens a picture with it before saving.
import {Scene,Mascot,Person,Claude,Phone,Window} from './scene'
import {Flow} from './flow'
import {MapPart} from './map'
for(const[name,is]of Object.entries({scene:Scene,dino:Mascot,person:Person,claude:Claude,phone:Phone,window:Window,flow:Flow,map:MapPart}))customElements.define('jam-'+name,is)
