import {randomUUID} from 'node:crypto'
import {defineConfig} from '@playwright/test'
if(!process.env.DIAG_E2E_ADMIN)process.env.DIAG_E2E_ADMIN=randomUUID()
if(!process.env.DIAG_E2E_REVIEW)process.env.DIAG_E2E_REVIEW=randomUUID()
const baseURL='http://127.0.0.1:19317'
export default defineConfig({
  testMatch:['check.mjs','d3.mjs','d4.mjs','d5.mjs'],workers:1,retries:0,reporter:'list',outputDir:'../.build/playwright',
  use:{channel:'chrome',baseURL,viewport:{width:1360,height:768},screenshot:'only-on-failure',actionTimeout:4500},
  webServer:{env:{DIAG_ADMIN_TOKEN:process.env.DIAG_E2E_ADMIN,DIAG_REVIEW_TOKEN:process.env.DIAG_E2E_REVIEW},cwd:'..',command:'.build\\diag-test.exe -data .build/browser-'+Date.now()+' -example -port 19317',url:baseURL+'/api/flows',reuseExistingServer:false,timeout:10000}
})
