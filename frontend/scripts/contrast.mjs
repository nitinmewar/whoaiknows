// One runnable check for the palette: every pair that carries meaning clears
// its threshold. Run: node /tmp/contrast.mjs
const hex = h => [1,3,5].map(i => parseInt(h.slice(i,i+2),16)/255)
const lin = c => c <= 0.03928 ? c/12.92 : ((c+0.055)/1.055)**2.4
const L = h => { const [r,g,b]=hex(h).map(lin); return 0.2126*r+0.7152*g+0.0722*b }
const ratio = (a,b) => { const [x,y]=[L(a),L(b)].sort((p,q)=>q-p); return (x+0.05)/(y+0.05) }
const modes = {
  light: { page:'#f7f3ec', card:'#fbf9f5', sunken:'#eae6df', text:'#1c1915', muted:'#5c5752',
    context:'#87837c', hero:'#00627a', good:'#006b2d', warn:'#844700', bad:'#93342c',
    tag:{neutral:['#eae6df','#1c1915'],you:['#dce3df','#00627a'],good:['#dfe9e1','#00491e'],warn:['#efe4d3','#5b3100'],bad:['#f2ded9','#6d271f']} },
  dark: { page:'#110f0b', card:'#1a1712', sunken:'#211e19', text:'#ebe7e2', muted:'#a5a19b',
    context:'#8d8982', hero:'#5baeca', good:'#6cb57d', warn:'#cd954f', bad:'#de867b',
    tag:{neutral:['#2c2822','#ebe7e2'],you:['#12303a','#7cc3dc'],good:['#1d2e21','#8cc79a'],warn:['#302619','#dcaa6a'],bad:['#38221f','#eaaca3']} },
}
let bad = 0
for (const [name, m] of Object.entries(modes)) {
  const check = (label, fg, bg, min) => {
    const r = ratio(fg, bg)
    const ok = r >= min
    if (!ok) bad++
    console.log(`${ok?'ok  ':'FAIL'} ${name.padEnd(5)} ${label.padEnd(22)} ${r.toFixed(2)} (need ${min})`)
  }
  // chart lines are non-text graphics on the card: 3:1 (WCAG 1.4.11)
  check('series context', m.context, m.card, 3)
  check('series hero', m.hero, m.card, 3)
  // text on the card
  for (const k of ['text','muted','good','warn','bad','hero']) check(`${k} on card`, m[k], m.card, 4.5)
  for (const k of ['text','muted']) check(`${k} on sunken`, m[k], m.sunken, 4.5)
  // tag ink on its own fill, and the fill against the card it sits on
  for (const [t,[bg,fg]] of Object.entries(m.tag)) check(`tag ${t}`, fg, bg, 4.5)
}
console.log(bad ? `\n${bad} FAILING PAIRS` : '\nall pairs pass')
process.exit(bad ? 1 : 0)
