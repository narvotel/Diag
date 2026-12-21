import {ref,watch,type Ref} from 'vue'
import {api,type Trace} from './domain'

// A stream owns one run. A local command suspends it until the authoritative
// command response arrives. Vue also invalidates the watcher on unmount.
export function useRunEvents(run:Ref<Trace>,busy:Ref<boolean>){
  const status=ref('')
  watch(busy,(pending,_,cleanup)=>{
    status.value=pending?'提交中':''
    const active=()=>['running','waiting'].includes(run.value.Status)
    if(pending||!active())return
    const id=run.value.ID
    const path='runs/'+encodeURIComponent(id)
    let stopped=false,delay=1000,timer=0
    let stream:EventSource|undefined
    function stop(){
      stopped=true
      stream?.close()
      clearTimeout(timer)
      status.value=''
    }
    cleanup(stop)
    function accept(next:Trace){
      if(stopped||next.ID!==id)return
      run.value=next
      if(!active())stop()
    }
    function reconnect(){
      stream?.close()
      stream=undefined
      if(stopped)return
      status.value='连接中断 · 重连中'
      // One reconciliation per failed connection, never a steady hot poll.
      let current=true
      api<Trace>(path).then(next=>{if(current)accept(next)}).catch(()=>{})
      timer=window.setTimeout(()=>{current=false;connect()},delay)
      delay=Math.min(15000,delay*2)
    }
    function connect(){
      if(stopped)return
      try{
        const source=new EventSource('/api/'+path+'/events')
        stream=source
        source.onmessage=event=>{
          if(source!==stream||stopped)return
          try{
            const next:Trace=JSON.parse(event.data)
            if(next.ID!==id)throw Error()
            status.value='实时同步'
            delay=1000
            accept(next)
          }catch{reconnect()}
        }
        source.onerror=()=>{if(source===stream)reconnect()}
      }catch{reconnect()}
    }
    status.value='连接中'
    connect()
  },{immediate:true,flush:'sync'})
  return status
}
