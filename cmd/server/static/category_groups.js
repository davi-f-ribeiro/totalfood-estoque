(()=>{
 const form=document.getElementById('groupCreate');
 if(!form)return;
 const parent=document.getElementById('groupParent'),name=document.getElementById('groupName');
 const message=document.getElementById('groupMessage'),tree=document.getElementById('groupTree');
 const submit=form.querySelector('button');
 async function refresh(){
  const rows=await api('/api/admin/groups');
  const previous=parent.value;
  parent.replaceChildren(new Option('Criar grupo principal',''));
  tree.replaceChildren();
  for(const root of rows.filter(row=>!row.parent_id)){
   parent.add(new Option(root.name,root.id));
   const details=document.createElement('details'),summary=document.createElement('summary');
   const children=rows.filter(row=>row.parent_id===root.id);
   summary.textContent=root.name+' ('+children.length+')';
   details.append(summary);
   for(const child of children){
    const p=document.createElement('p');p.textContent=child.name;details.append(p);
   }
   tree.append(details);
  }
  parent.value=previous;
 }
 form.onsubmit=async event=>{
  event.preventDefault();
  if(submit.disabled)return;
  submit.disabled=true;
  try{
   const saved=await api('/api/admin/groups',{method:'POST',body:JSON.stringify({name:name.value,parent_id:Number(parent.value)})});
   name.value='';message.textContent=saved.name+' cadastrado.';
   await refresh().catch(()=>{message.textContent+=' Recarregue para atualizar a lista.'});
  }catch(err){message.textContent=uiErrorMessage(err,'Não foi possível cadastrar o grupo.')}
  finally{submit.disabled=false}
 };
 refresh().catch(()=>{message.textContent='Falha ao carregar grupos. Recarregue a página.'});
})();
