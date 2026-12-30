// プラグインの版を上げたときに、変更内容が CHANGELOG.md に書かれていることを検査する。書き方の誤りも表示する。
//   node tests/changes.mjs [plugin.json]
import {readFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {changes} from '../web/page/changes.mjs'
const plugin=process.argv[2]?resolve(process.argv[2]):join(import.meta.dirname,'../plugins/jamlow/plugin.json')
const {version}=JSON.parse(readFileSync(plugin,'utf8')),{list,bad}=changes()
if(list[0]?.version!==version)bad.unshift(`CHANGELOG.md に、${version} の変更内容がない（先頭は ${list[0]?.version??'なし'}）`)
for(const b of bad)console.log(`理由：${b}`)
if(bad.length)process.exit(1)
console.log(`合格。${list.length}件のバージョンに、変更内容がある`)
