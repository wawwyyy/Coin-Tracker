const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
let methods, requests = [], notifications = [], reloaded = false;
const context = {
    document: {
        addEventListener() {},
        getElementById(id) {
            return {value: {login:'other', telegram_id:'101', tgcode:'a'.repeat(32)}[id]};
        }
    },
    Vue: function(config) { methods = config.methods; },
    fetch: async (url, opts) => {
        requests.push([url, JSON.parse(opts.body)]);
        return {ok:true, status: requests.length===1 ? 202 : 200};
    },
    window: {alert:s=>notifications.push(s), location:{reload(){reloaded=true}}}
};
vm.runInNewContext(fs.readFileSync('public/scripts/Profile.js','utf8'),context);
methods.showNotification=s=>notifications.push(s);
(async () => {
    await methods.submitTgId();
    assert.deepEqual(requests[0],['/api/submitTgId',{telegram_id:'101'}]);
    assert.equal(reloaded,false);
    await methods.confirmTg();
    assert.deepEqual(requests[1],['/api/confirmTelegramIdToken',{telegram_id_token:'a'.repeat(32)}]);
    assert.equal(reloaded,true);
    console.log("PASS profile: ID only, then code only; no client login, reload after confirmation");
})().catch(err=>{console.error(err);process.exitCode=1;});
