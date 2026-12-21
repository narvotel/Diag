import {test,expect} from '@playwright/test'
import {mkdtemp,writeFile} from 'node:fs/promises'
import {resolve} from 'node:path'

const evidence='../.local/'+(process.env.DIAG_EVIDENCE||'d5')+'/regression/d4/'
const button=(page,name)=>page.getByRole('button',{name,exact:true})
async function api(request,path,data,admin=false){
  const r=await request.fetch('/api/'+path,{method:data===undefined?'GET':'POST',data,
    headers:admin?{Authorization:'Bearer '+process.env.DIAG_E2E_ADMIN}:{}})
  if(!r.ok())throw Error(path+' · '+await r.text())
  const body=await r.json()
  if(body.issues)throw Error(JSON.stringify(body.issues))
  return body
}
async function example(request){
  const flow=(await api(request,'flows')).find(f=>f.name.startsWith('冷却回路异常排查'))
  return api(request,'flows/'+flow.id)
}
async function publish(request,src,edit){
  const process=structuredClone(src.Releases[0].Process)
  edit(process.graph)
  const f=await api(request,'flows',{import:{projectId:src.ID,revisionId:'d4',processes:[process]}})
  return api(request,'flows/'+f.ID+'/publish',{stamp:f.Stamp,note:'回放验证'})
}
const start=(r,f,args={})=>api(r,'flows/'+f.ID+'/runs',{mode:'serial',release:f.Releases[0].ID,limit:2,...args})

test('D4 / SSE disconnect, snapshot recovery and remote task completion',async({page:p,request})=>{
  const run=await start(request,await example(request))
  expect(run.Status).toBe('waiting')
  let streams=0,reads=0
  p.on('request',r=>{if(r.url().endsWith('/api/runs/'+run.ID))reads++})
  await p.route('**/api/runs/*/events',r=>++streams===1?r.abort('failed'):r.continue())
  await p.goto('/#run/'+run.ID)
  await expect(p.locator('.sync')).toContainText('重连中')
  await expect(p.locator('.sync')).toHaveText('实时同步')
  const task=run.Visits.find(v=>v.Task)
  await api(request,'runs/'+run.ID,{action:'answer',task:task.Task,choice:'default'})
  await expect(button(p,'结束本轮')).toBeVisible()
  await api(request,'runs/'+run.ID,{action:'stop'})
  await expect(p.locator('.tools')).toContainText('已终止')
  await expect(p.locator('.sync')).toBeEmpty()
  await p.waitForTimeout(1200)
  expect({streams,reads}).toEqual({streams:2,reads:2})
  console.log('PASS SSE',run.ID,'disconnect + 1 snapshot + 1 reconnect; peer answer and stop; no terminal polling')
})

// Measure the actual rendered SVG after SDK fit-to-screen, including rounded bends.
async function labels(page){
  const result=await page.locator('.replay').evaluate(el=>{
    const labels=[...el.querySelectorAll('.fc-port text')]
    const rects=labels.map(l=>l.getBoundingClientRect())
    const collisions=[]
    for(const edge of el.querySelectorAll('path.fc-edge__line')){
      const matrix=edge.getScreenCTM(),len=edge.getTotalLength()
      for(let i=0;i<=len;i++){
        const pt=edge.getPointAtLength(i).matrixTransform(matrix)
        if(rects.some(r=>pt.x>=r.left-1&&pt.x<=r.right+1&&pt.y>=r.top-1&&pt.y<=r.bottom+1)){
          collisions.push([pt.x,pt.y]);break
        }
      }
    }
    return {text:labels.map(l=>l.textContent).sort(),visible:rects.every(r=>r.width>0&&r.height>0),collisions}
  })
  expect(result).toEqual({text:['是','否','是','否'].sort(),visible:true,collisions:[]})
}

async function renderFixtures(p,request,source){
  const project='检测图谱',module='signals'
  const root=await mkdtemp(resolve('../.build/replay-'))
  const plots=await p.evaluate(()=>[0,1].map(which=>{
    const c=document.createElement('canvas')
    c.width=900;c.height=440
    const ctx=c.getContext('2d')
    ctx.fillStyle='#f3f7fa';ctx.fillRect(0,0,900,440)
    ctx.fillStyle='#18344b';ctx.font='bold 22px Microsoft Yahei'
    ctx.fillText(which?'换热器出口  /  温度稳定段':'换热器入口  /  温度稳定段',62,48)
    ctx.font='17px Microsoft Yahei'
    for(let i=0;i<=5;i++){
      ctx.fillStyle='#496075'
      ctx.fillText(90-5*i+'',38,92+i*54)
      ctx.fillStyle='#c6d5e0';ctx.fillRect(70,86+i*54,775,1)
    }
    for(let i=0;i<=10;i++){
      ctx.fillStyle='#496075';ctx.fillText(i+'',67+i*77,390)
      ctx.fillStyle='#c6d5e0';ctx.fillRect(70+i*77,86,1,270)
    }
    ctx.fillStyle='#496075';ctx.fillText('℃',35,52);ctx.fillText('秒',855,390)
    ctx.strokeStyle='#1269ad';ctx.lineWidth=3;ctx.beginPath()
    for(let i=0;i<=200;i++)ctx.lineTo(70+3.85*i,165+which*83+Math.sin(i/9+which)*22+Math.cos(i/4)*6)
    ctx.stroke()
    return c.toDataURL().split(',')[1]
  }))
  await writeFile(resolve(root,'signals.py'),[
    'from base64 import b64decode',
    'def images():',
    '    return {"images":[b64decode(x) for x in '+JSON.stringify(plots)+']}',
    'def curve():',
    '    return [0.42,0.47,0.49,0.43,0.45,0.51,0.56,0.48,0.45]'
  ].join('\n'))
  await api(request,'projects',{name:project,module,root,exports:['images','curve']},true)
  const sheet=await p.context().newPage()
  await sheet.setContent('<title>冷却回路检测记录</title><main style="margin:48px;color:#143a5a;font:16px Microsoft Yahei"><h1>冷却回路检测记录</h1><hr><p>换热器入口温度　82 ℃</p><p>回路压力　0.45 MPa</p><p>试验台数据，仅供附件预览验证。</p></main>')
  const pdf=await sheet.pdf()
  await sheet.close()
  const attachments=[]
  for(const [name,content] of [['工况说明.txt','仅用于回放验证'],['仪表.svg','<svg></svg>'],['读数.csv','t,v\n1,42'],['采样.png',Buffer.from(plots[0],'base64')],['附录.pdf',pdf],['索引.html','<html></html>'],['配置.xml','<doc/>']]){
    const {hash}=await api(request,'files/',Buffer.from(content))
    attachments.push({name,hash})
  }
  return publish(request,source,g=>{
    g.name='冷却回路 · 现场信号'
    const temp=g.nodes.find(n=>n.id==='temperature').meta.diag
    const pressure=g.nodes.find(n=>n.id==='pressure').meta.diag
    temp.slots.present={project,module,interface:'images',view:'image',arguments:{}}
    pressure.slots.present={project,module,interface:'curve',view:'line',arguments:{}}
    g.nodes.find(n=>n.id==='work').meta.diag={attachments}
  })
}

test('D4 / real releases, failure classes, image inspection, curve and safe files',async({page:p,request})=>{
  test.setTimeout(110000)
  const faults=[]
  p.on('pageerror',e=>faults.push(e.message))
  p.on('dialog',async d=>{faults.push('unexpected native dialog');await d.dismiss()})
  const src=await example(request)
  const serial=await start(request,src)
  const fail=await start(request,src,{values:{temperature:66,pressure:-2}})
  expect(fail.Visits.some(v=>v.Task&&v.Reason.startsWith('execution/'))).toBe(true)
  const single=await publish(request,src,g=>{
    g.name='冷却回路 · 单向排查'
    g.edges=g.edges.filter(e=>!(e.source==='temperature'&&e.sourcePort==='no'))
  })
  let end=await start(request,single,{mode:'manual'})
  for(const choice of ['temperature','no']){
    end=await api(request,'runs/'+end.ID,{action:'answer',task:end.Visits.find(v=>v.Task).Task,choice,reason:'现场复查'})
  }
  expect(end.Status).toBe('failed')
  expect(end.Visits.at(-1).Reason).toBe('route/no-successor')
  expect(end.Visits.some(v=>v.Task)).toBe(false)
  await p.goto('/')
  const f=await renderFixtures(p,request,src)
  const media=await start(request,f,{mode:'parallel'})
  expect(media.Visits.filter(v=>v.Result?.view).map(v=>v.Result.view.type).sort(),JSON.stringify(media.Visits.map(v=>v.Reason))).toEqual(['image','line'])
  console.log('PASS real runs',serial.ID,fail.ID,end.ID,media.ID,'execution pending / route closed / multi-image and curve')
  const visit=title=>button(p.locator('.log'),title).click()
  const click=name=>button(p,name).click()
  for(const [width,height] of [[1440,900],[1280,800]]){
    for(const theme of ['light','dark']){
      await p.setViewportSize({width,height})
      await p.goto('/#sources')
      if(await p.locator('.product').getAttribute('data-theme')!==theme)await click(theme==='dark'?'深色':'浅色')
      const shot=async name=>{
        await p.evaluate(()=>document.fonts.ready)
        await expect(p.locator('.product')).toHaveAttribute('data-theme',theme)
        await p.screenshot({path:evidence+name+'-'+theme+'-'+width+'.png',animations:'disabled'})
      }
      await click('凭据设置')
      const note=p.locator('#access small')
      expect(await note.evaluate(x=>{
        const box=x.closest('.ds-dialog__body'),r=document.createRange()
        r.selectNodeContents(x)
        const rect=box.getBoundingClientRect(),lines=[...r.getClientRects()]
        return getComputedStyle(x).whiteSpace==='normal'&&lines.length>=2&&lines.every(b=>b.right<=rect.right&&b.bottom<=rect.bottom)
      })).toBe(true)
      await shot('01-access')
      await click('取消')
      await p.goto('/#run/'+serial.ID)
      await expect(p.locator('.sync')).toHaveText('实时同步')
      await visit('采集工况')
      await expect(p.locator('.calls small')).toHaveText(['构造'])
      await visit('水温超限')
      await expect(p.locator('.calls small')).toHaveText(['拉取','处理','展示','判定'])
      await expect(p.locator('.calls')).not.toContainText(/fetch|process|present|decide/)
      await labels(p)
      await shot('02-calls')
      for(const [run,label,hint,name] of [[end,'排查失败','无匹配分支','03-route'],[fail,'执行报错','已挂起','04-execution']]){
        await p.goto('/#run/'+run.ID)
        for(const area of ['.tools','.log','.inspector'])await expect(p.locator(area+' .incident')).toContainText(label)
        await expect(p.locator('.explanation')).toContainText(hint)
        await expect(button(p,'结束分支')).toHaveCount(run===end?0:1)
        await shot(name)
      }
      await p.goto('/#run/'+media.ID)
      await expect(p.locator('.tools')).toContainText('现场信号')
      await expect(p.locator('.attachments')).toBeVisible()
      const attachments=f.Releases[0].Process.graph.nodes.find(n=>n.id==='work').meta.diag.attachments
      for(const {name} of attachments){
        const allowed=!/svg|html|xml/.test(name)
        const file=p.getByRole('link',{name:'下载 '+name,exact:true})
        const preview=p.getByRole('link',{name:'预览 '+name,exact:true})
        await expect(preview).toHaveCount(allowed?1:0)
        await expect(file).toHaveAttribute('download',name)
        if(allowed)await expect(preview).toHaveAttribute('rel','noopener noreferrer')
        const response=await request.get(await (allowed?preview:file).getAttribute('href'))
        expect(response.headers()['content-disposition']).toBe(allowed?'inline':'attachment')
        expect(response.headers()['x-content-type-options']).toBe('nosniff')
        if(width===1440&&theme==='light'){
          if(allowed){
            const [page]=await Promise.all([p.context().waitForEvent('page',{timeout:3500}),preview.click()])
            await page.waitForLoadState('domcontentloaded')
            if(name.endsWith('.png'))await page.locator('img').evaluate(img=>img.decode())
            else if(name.endsWith('.pdf')){
              expect(await page.evaluate(()=>document.contentType)).toBe('application/pdf')
              await page.waitForTimeout(750)
              await page.screenshot({path:evidence+'preview/pdf.png'})
            }
            else await expect(page.locator('body')).toContainText(name.endsWith('.csv')?'t,v':'仅用于回放验证')
            expect(await page.evaluate(()=>window.opener===null)).toBe(true)
            await page.close()
          }else{
            const [dl]=await Promise.all([p.waitForEvent('download',{timeout:3500}),file.click()])
            expect(dl.suggestedFilename()).toBe(name)
            expect(await dl.failure()).toBeNull()
          }
        }
      }
      await shot('05-files')
      await visit('水温超限')
      await click('查看第 2 张')
      await expect(p.locator('.picture')).toContainText('2 / 2')
      await p.locator('.picture img').evaluate(img=>img.decode())
      await shot('06-gallery')
      await click('打开现场图像')
      await click('上一张')
      await click('下一张')
      await click('放大')
      const stage=p.locator('.stage')
      await expect(p.locator('.viewer-bar output')).toHaveText('125%')
      const b=await stage.boundingBox()
      const left=await stage.evaluate(x=>x.scrollLeft)
      await p.mouse.move(b.x+400,b.y+200)
      await p.mouse.down()
      await p.mouse.move(b.x+365,b.y+186,{steps:4})
      await p.mouse.up()
      expect(await stage.evaluate(x=>x.scrollLeft)).toBeGreaterThan(left)
      await stage.evaluate(x=>x.scrollTo(0,0))
      await shot('07-zoom')
      await click('缩小')
      await click('缩小')
      await expect(p.locator('.viewer-bar output')).toHaveText('75%')
      await click('重置')
      await expect(p.locator('.viewer-bar output')).toHaveText('100%')
      await p.keyboard.press('Escape')
      await visit('压力超限')
      await expect(p.locator('.plot')).toContainText('0.56')
      await expect(p.locator('.plot')).toContainText('0.42')
      await p.locator('.plot circle').nth(6).hover()
      await expect(p.locator('.plot output')).toHaveText('采样点 7 · 读数 0.56')
      await shot('08-curve')
      console.log('PASS',theme,width,height,'dialog wrap, 4 SVG labels clear, 5 stages, 2 failures, 7 files, pan/zoom, 0.42–0.56 hover')
    }
  }
  await p.goto('/#run/'+fail.ID)
  await click('回退至「水温超限」')
  await p.getByPlaceholder('回退原因（必填）').fill('再次确认水温分支')
  await click('是')
  await expect(button(p,'确认完成')).toBeVisible()
  await expect(p.locator('.tools .incident')).toHaveCount(0)
  await expect(p.locator('.log')).toContainText('已失效')
  const early=await start(request,src,{values:{temperature:-2}})
  await p.goto('/#run/'+early.ID)
  await expect(p.locator('.explanation')).toContainText('此前无可回退到访')
  await click('结束分支')
  await expect(p.locator('.tools .incident')).toContainText('分支结束')
  await expect(button(p,'结束分支')).toHaveCount(0)
  console.log('PASS manual rollback after execution error and explicit finish when no previous eligible visit')
  expect(faults).toEqual([])
})
