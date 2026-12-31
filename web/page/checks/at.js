// Where the checks find the built page and the data. JAMLOW_DATA points at the real data (a folder of <collection>/<id>.json, such as the backup); without it the test data beside this file is used.
const path=require('path');
module.exports={OUT:path.join(__dirname,'../out'),DATA:path.join(process.env.JAMLOW_DATA||path.join(__dirname,'data'),'/'),BIN:path.join(__dirname,'../node_modules/.bin')};
// Home shows one status at a time. With `tabs(p)` a click on something that stands under another status first presses the statuses, as a person would.
const show=async(p,sel)=>{for(let n=0;n<12;n++){if(!await p.locator('.strip').count()||await p.locator(sel).count())return;await p.waitForTimeout(100)}const tabs=p.locator('.strip>button');for(let i=0;i<await tabs.count();i++){await tabs.nth(i).click();const all=p.locator('.quiet:has-text("すべて表示")');if(await all.count())await all.first().click();await p.waitForTimeout(60);if(await p.locator(sel).count())return}};
module.exports.show=show;module.exports.tabs=p=>{const click=p.click.bind(p);p.click=async(sel,o)=>{await show(p,sel);return click(sel,o)};return p};
/** The buttons in sight whose words only have a line under them: a button always has a frame (P-74). Runs in the page. */
module.exports.lined=()=>[...document.querySelectorAll('button')].filter(b=>b.getClientRects().length&&[b,...b.querySelectorAll('*')].some(e=>getComputedStyle(e).textDecorationLine.includes('underline'))).map(b=>b.innerText);

/** Goes through the conditions of an item that waits for acceptance, up to the result with its last press. */
module.exports.walk=async p=>{await p.locator('button:has-text("確認を始める")').click();await p.waitForTimeout(250);for(let i=0;i<9&&!await p.locator('.walk[aria-label="確認の結果"]').count();i++){await p.locator('.walk .main').click();await p.waitForTimeout(250)}};
