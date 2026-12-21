from playwright.sync_api import sync_playwright,expect
import tempfile,subprocess,os
from pathlib import Path

testDir=tempfile.TemporaryDirectory()
def start():
 global proc,url
 proc=subprocess.Popen([str(Path('editor-check').resolve())],stdout=subprocess.PIPE,env={**os.environ,'XDG_CONFIG_HOME':testDir.name})
 url=proc.stdout.readline().decode().strip()
def stop():
 proc.terminate()
 proc.wait(timeout=4)
errors=[]
def opened():
 p=b.new_page(viewport={'width':1366,'height':825})
 p.set_default_timeout(3000)
 p.on('pageerror', lambda e: errors.append(str(e)))
 p.on('dialog',lambda d:d.accept(d.default_value) if d.type=='prompt' else d.accept())
 p.goto(url)
 p.wait_for_selector('#label')
 return p
def save():
 p.click('#save')
 expect(p.locator('#saved')).to_have_text('Saved locally')
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.environ.get('CHROMIUM'))
 start()
 try:
  p=opened()
  expect(p.locator('#saved')).to_have_text('Saved locally')
  for w,h in [(1366,825),(1024,720),(390,844),(1440,900)]:
   p.set_viewport_size(dict(width=w,height=h))
   print(w,h,p.evaluate('[document.body.scrollWidth,document.body.scrollHeight]'))
   p.screenshot(path=str(Path(testDir.name)/f'check{w}.png'),full_page=True)
  p.click('#settings')
  p.click('#pause')
  expect(p.locator('#pause')).to_have_text('Resume actions')
  p.click('#pause')
  p.select_option('#rotation','180')
  p.click('#close')
  p.locator('#library button').filter(has_text='Website').drag_to(p.locator('[data-index="1"]'))
  p.fill('#value input','https://example.org/')
  p.fill('#label','Link')
  p.click('#changeIcon')
  p.click('[data-icon="heart"]')
  p.click('[data-index="10"]')
  for turn,command in [('0','Volume down'),('2','Volume up')]:
   p.click(f'[data-dir="{turn}"]')
   p.click('#library button:text-is("Volume")')
   expect(p.locator('#value select')).to_have_value(command)
  p.click('[data-dir="2"]')
  p.click('#library button:has-text("Hotkey")')
  p.locator('#value input').press('Control+Shift+J')
  expect(p.locator('#value input')).to_have_value('Ctrl+Shift+J')
  save()
  q=opened()
  q.fill('#label','Stale')
  p.click('#addPage')
  p.click('[data-index="2"]')
  p.click('#library button:has-text("Multi-action")')
  p.select_option('select.kind','text')
  p.fill('textarea','A useful snippet.')
  p.click('#addStep')
  p.click('#changeIcon')
  p.set_input_files('input[type=file]',str(Path(testDir.name)/'check390.png'))
  p.wait_for_selector('dialog',state='hidden')
  save()
  q.click('#save')
  expect(q.locator('#toast')).to_contain_text('another editor')
  q.close()
  p.click('#manage')
  p.fill('#name','Audio')
  p.click('#new')
  p.click('#library button:has-text("Go to page")')
  p.locator('#value select').select_option(label='Studio · Page 2')
  save()
  p.click('#test')
  expect(p.locator('#profileMenu')).to_contain_text('Studio')
  # A profile can change only its capitalization, but not copy another name.
  p.click('#manage')
  p.evaluate("window.prompt=()=>'STUDIO'")
  p.click('#rename0')
  expect(p.locator('#profileMenu')).to_contain_text('STUDIO')
  p.evaluate("window.prompt=()=>'audio'")
  p.click('#rename0')
  expect(p.locator('#toast')).to_contain_text('unique name')
  p.evaluate("window.prompt=()=>'Studio'")
  p.click('#rename0')
  p.evaluate("window.prompt=(_,value)=>value")
  p.click('#copy0')
  expect(p.locator('#profileMenu')).to_contain_text('Studio copy')
  p.click('#delPage')
  save()
  p.click('#manage')
  p.click('#delete2')
  save()
  stop()
  start()
  p.close()
  p=opened()
  p.click('[data-index="1"]')
  expect(p.locator('#label')).to_have_value('Link')
  expect(p.locator('#value input')).to_have_value('https://example.org/')
  p.click('[data-index="10"]')
  p.click('[data-dir="2"]')
  expect(p.locator('#value input')).to_have_value('Ctrl+Shift+J')
  p.click('#pages [data-page]:text-is("3")')
  p.click('[data-index="2"]')
  expect(p.locator('textarea')).to_have_value('A useful snippet.')
  # Supply the actual Dialtone artwork as a simulated Windows shell response.
  import base64,json,struct
  ico=Path('dialtone.ico').read_bytes()
  size,offset=struct.unpack_from('<II',ico,6+5*16+8)
  png=ico[offset:offset+size]
  assert png.startswith(b'\x89PNG')
  art='data:image/png;base64,'+base64.b64encode(png).decode()
  requests=[]
  def shell_icon(route):
   path=route.request.post_data_json['path']
   requests.append(path)
   route.fulfill(json=art if path.endswith('.exe') else '')
  p.route('**/icon',shell_icon)
  target=r'C:\Program Files\Dialtone\Dialtone.exe'
  p.route('**/browse',lambda route:route.fulfill(json=target))
  p.click('[data-index="0"]')
  p.click('#library button:has-text("Open app or file")')
  p.click('#value button')
  expect(p.locator('#icon-status')).to_have_text('Windows icon')
  expect(p.locator('#label')).to_have_value('')
  save()
  def saved_key():
   layout=json.loads((Path(testDir.name)/'Dialtone'/'layout.json').read_text())
   return next(pg for profile in layout['profiles'] for pg in profile['pages'] if pg['id']==layout['active'])['keys'][0]
  k=saved_key()
  assert k['art']==art and k['appIcon'] and k['value']==target
  # Check the actual rotated JPEG for the LCD, including the orange logo stripe.
  assert p.evaluate("""async jpg=>{
    const img=new Image()
    img.src='data:image/jpeg;base64,'+jpg
    await img.decode()
    const c=document.createElement('canvas'),ctx=c.getContext('2d')
    ctx.drawImage(img,0,0)
    const data=ctx.getImageData(0,0,64,64).data
    let orange=0
    for(let i=0;i<data.length;i+=4)if(data[i]>180 && data[i+1]<160 && data[i+2]<115)orange++
    return img.width===64 && img.height===64 && orange>40
  }""",k['jpeg'])
  p.fill('#value input','C:/missing.txt')
  expect(p.locator('#icon-status')).to_contain_text('unavailable')
  save()
  assert not saved_key().get('art') and saved_key()['jpeg']!=k['jpeg']
  p.fill('#value input','"C:/Test App.exe"')
  save()
  assert saved_key()['art']==art and saved_key()['value']=='C:/Test App.exe'
  p.click('#changeIcon')
  p.click('[data-icon="heart"]')
  p.fill('#value input',target)
  save()
  assert not saved_key()['appIcon'] and saved_key()['icon']=='heart'
  p.click('#changeIcon')
  p.click('#useAppIcon')
  expect(p.locator('#icon-status')).to_have_text('Windows icon')
  save()
  assert saved_key()['art']==art
  before=len(requests)
  p.click('[data-index="6"]')
  p.click('#library button:has-text("Open app or file")')
  p.fill('#value input',target)
  save()
  p.reload()
  expect(p.locator('#icon-status')).to_have_text('Windows icon')
  assert len(requests)==before
  print('App icon workflow passed')
  print('Browser errors:',errors)
  assert not errors

  print('Editor integration passed')
 except Exception:
  p.screenshot(path='editor-failure.png',full_page=True)
  print(errors,p.locator('body').inner_text()[-500:])
  raise
 finally:
  stop();b.close()
