import { useId } from 'react'
import type { Grade4ObservatoryState } from '../../lib/api'

type ObservatoryProps = {
  compact?: boolean
  lit?: boolean
  celebrate?: boolean
  still?: boolean
  evolution?: Grade4ObservatoryState
  className?: string
}

// The same ridge appears at arrival, during instruction and on completion.
// The lights change only when the caller has a saved result to celebrate.
export function Observatory({ compact = false, lit = false, celebrate = false, still = false, evolution, className }: ObservatoryProps) {
  const id = 'ridge' + useId().replace(/[^\w-]/g, '')
  const paint = (name: string) => 'url(#' + id + name + ')'
  const shape = (name: string) => '#' + id + name
  const litLanternCount = evolution ? Math.max(0, Math.min(8, evolution.lit_lanterns)) : lit ? 8 : 0
  const anyLit = lit || litLanternCount > 0
  return (
    <svg aria-hidden="true" focusable="false" viewBox={compact ? '56 71 880 290' : '0 0 1000 620'}
      width="100%" data-observatory={compact ? 'ridge' : 'landscape'}
      data-observatory-still={celebrate || still ? 'true' : undefined} className={className}
      preserveAspectRatio="xMidYMid slice" style={{ display: 'block' }}>
      <defs>
        <linearGradient id={id + 'sky'} x2="0" y2="1">
          <stop stopColor="#091735" />
          <stop offset=".27" stopColor="#203462" />
          <stop offset=".46" stopColor="#5d6198" />
          <stop offset=".61" stopColor="#d28d97" />
          <stop offset=".73" stopColor="#ffd391" />
          <stop offset="1" stopColor="#263157" />
        </linearGradient>
        <radialGradient id={id + 'light'}>
          <stop stopColor="#fff3c3" stopOpacity=".93" />
          <stop offset=".3" stopColor="#ffb46d" stopOpacity=".48" />
          <stop offset="1" stopColor="#fd9293" stopOpacity="0" />
        </radialGradient>
        <radialGradient id={id + 'mist'}>
          <stop stopColor="#b1d7ff" stopOpacity=".4" />
          <stop offset="1" stopColor="#afc7e6" stopOpacity="0" />
        </radialGradient>
        <linearGradient id={id + 'lake'} x2=".05" y2="1">
          <stop stopColor="#f5b998" />
          <stop offset=".34" stopColor="#8e83a5" />
          <stop offset=".74" stopColor="#42618a" />
          <stop offset="1" stopColor="#203352" />
        </linearGradient>
        <linearGradient id={id + 'dome'} x1=".07" x2=".94" y1=".2" y2=".58">
          <stop stopColor="#ffdba5" />
          <stop offset=".085" stopColor="#89cacc" />
          <stop offset=".33" stopColor="#41879d" />
          <stop offset=".58" stopColor="#285572" />
          <stop offset=".86" stopColor="#162d4c" />
          <stop offset="1" stopColor="#10213c" />
        </linearGradient>
        <linearGradient id={id + 'tower'}>
          <stop stopColor="#faaf79" />
          <stop offset=".06" stopColor="#b47960" />
          <stop offset=".43" stopColor="#654457" />
          <stop offset=".76" stopColor="#303048" />
          <stop offset="1" stopColor="#17233c" />
        </linearGradient>
        <linearGradient id={id + 'brass'} x2="0" y2="1">
          <stop stopColor="#fff3bf" />
          <stop offset=".22" stopColor="#e4aa5a" />
          <stop offset=".57" stopColor="#8b5939" />
          <stop offset="1" stopColor="#402c32" />
        </linearGradient>
        <linearGradient id={id + 'path'} x2=".3" y2="1">
          <stop stopColor="#ffcd81" />
          <stop offset=".31" stopColor="#a36d64" />
          <stop offset="1" stopColor="#36374f" />
        </linearGradient>
        <linearGradient id={id + 'tail'}>
          <stop stopColor="#fff4c1" stopOpacity="0" />
          <stop offset="1" stopColor="#fff4c1" />
        </linearGradient>
        <linearGradient id={id + 'aurora'} x1="0" y1="0" x2="1" y2="0.4">
          <stop stopColor="#4be3c1" stopOpacity="0" />
          <stop offset=".28" stopColor="#69e8cb" stopOpacity=".36" />
          <stop offset=".58" stopColor="#ffd78c" stopOpacity=".32" />
          <stop offset=".84" stopColor="#89b8ff" stopOpacity=".24" />
          <stop offset="1" stopColor="#89b8ff" stopOpacity="0" />
        </linearGradient>
        <linearGradient id={id + 'beam'} x1="0" y1="0.5" x2="1" y2="0.5">
          <stop stopColor="#fff4c4" stopOpacity=".58" />
          <stop offset="1" stopColor="#ffd885" stopOpacity="0" />
        </linearGradient>
        <path id={id + 'fir'} d="M0-110l-7 26 4-1-11 22 8-3-15 25 10-4-17 27 10-4-15 20 30-7v10h6V-9l33 7-19-22 11 4-18-26 9 3L6-66l8 4L3-85l4 1Z" />
        <path id={id + 'star'} d="M0-10C1-1 1-1 7 0 1 1 1 1 0 10-1 1-1 1-7 0-1-1-1-1 0-10" />
        <g id={id + 'lanternLit'}>
          <path d="M-1 0h2v-17h-2zM-6-15H6L4-27h-8zM-8-27h16l-8-6z" fill="#111c32" />
          <path d="M-3-17h6l-1-8h-4z" fill="#ffdf90" />
          <circle cy="-21" r="29" fill={paint('light')} />
          <circle cy="-21" r="2.2" fill="#fff6c5" />
        </g>
        <g id={id + 'lanternDim'}>
          <path d="M-1 0h2v-17h-2zM-6-15H6L4-27h-8zM-8-27h16l-8-6z" fill="#111c32" />
          <path d="M-3-17h6l-1-8h-4z" fill="#69809b" />
        </g>
        <g id={id + 'arch'}>
          <path d="M0 0v-34a9 9 0 0 1 18 0V0z" fill="#121d36" />
          <path d="M3-3v-30a6 6 0 0 1 12 0v30Z" fill="#ffd288" />
          <path d="M9-39v36M2-24h14" stroke="#774945" strokeWidth="1.7" />
        </g>
      </defs>
      <path fill={paint('sky')} d="M0 0H1000V620H0Z" />
      <ellipse cx="321" cy="405" rx="468" ry="168" fill={paint('light')} />
      <ellipse cx="285" cy="158" rx="163" ry="158" fill={paint('mist')} />
      {evolution?.aurora && (
        <g data-observatory-aurora="true">
          <path d="M90 126C255 32 455 156 665 78C785 34 890 66 968 118C876 96 774 74 662 116C458 192 260 80 90 156Z" fill={paint('aurora')} />
          <path d="M180 184C350 112 520 198 730 132C822 104 904 126 958 158C884 146 808 134 726 160C516 226 350 144 180 202Z" fill={paint('aurora')} opacity=".72" />
        </g>
      )}
      <g fill="#fff4d6">
        {Array.from({ length: compact ? 68 : 175 }, (_, i) => {
          const x = (i * 271 + i * i * 3.73 + 45) % 999
          const y = (i * 101 + i * i * 1.06 + 12) % 292
          return <circle key={i} cx={x} cy={y} r={.6 + (i % 5) * .24} opacity={.3 + (i % 8) * .09} />
        })}
        {[[96, 122], [158, 238], [396, 152], [432, 64], [763, 55], [902, 182], [872, 89], [662, 92]].map(([x, y], i) =>
          <use key={x} href={shape('star')} transform={`translate(${x} ${y}) scale(${.55 + (i % 3) * .21})`} />)}
      </g>
      <g fill="none" stroke="#e0e6ff" strokeWidth=".9" opacity=".38">
        <path d="M405 225Q606-14 855 112" strokeDasharray="3 6" />
        <path d="M35 23Q515 341 978 42" opacity=".36" />
        <path d="M114 175l38-41 40 8 23-37m-63 29-13-51 31-18" opacity=".68" />
      </g>
      <g fill="#f4f8ff">
        {[[114,175],[152,134],[192,142],[215,105],[139,83],[170,65]].map(([x,y]) => <circle key={x} cx={x} cy={y} r="2.4" />)}
      </g>
      {celebrate && (
        <g data-constellation="true">
          <path d="M114 175l38-41 40 8 23-37m-63 29-13-51 31-18" fill="none" stroke="#ffe29a" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
          {[[114,175],[152,134],[192,142],[215,105],[139,83],[170,65]].map(([x,y]) => (
            <g key={`c-${x}`}>
              <circle cx={x} cy={y} r="9" fill={paint('light')} />
              <circle cx={x} cy={y} r="3.1" fill="#fff7d4" />
            </g>
          ))}
        </g>
      )}
      <g transform="translate(285 158) rotate(-22)">
        <path fill="#ffedbe" d="M19-42A46 46 0 1 0 44 16 39 39 0 0 1 19-42" />
        <use href={shape('star')} x="26" y="-13" fill="#fff1d5" />
      </g>
      <path d="M0 0H140L0 2Z" fill={paint('tail')} transform="translate(622 29) rotate(153)" />
      <circle cx="497" cy="92" r="2.5" fill="#fff9d5" />
      <g fill="#efb9b5" opacity=".33">
        <path d="M36 274q74-12 132-7l105 7-179 3zm302-32 88-6 28 2 80 4-133 1zm379-26 204-8 79 7-158 1z" />
        <path d="M165 301q118-19 165-7l87 6zM451 280q81-15 160-2l-59 4z" />
      </g>
      {/* Receding ridges and the water between them. */}
      <path fill="#747296" d="m0 277 46-8 51 39 59-9 49 31 66-13 37 21 106-62 23 9 57-35 89 72 60-52 61 36 59-55 66 4 69-51 102 79v158H0Z" />
      <path fill="#d8a7ae" d="m345 317 69-41 23 9 57-35 56 46-45-23 12 17-28-22-35 30 3-12-28 11-15-9z" />
      <path fill="#4e5586" d="m0 324 35-38 45 22 89 24 69 31 58-16 31 6 84-30 58 29 77-29 64 7 34-24 47 21 49-42 44 5 70-41 20-24 84-35 42 51v222H0Z" />
      <path fill="#333f6d" d="m0 184 76 66 28-1 92 78 145 49 100 9 165-55 125-13 100-39 60 3 62-34 47-12v196H0Z" />
      <path fill="#60628c" d="m0 184 76 66 28-1 92 78 145 49-141-31-103-56-31-6z" />
      <path fill="#242e58" d="M0 285q87 4 145 58l107 38 111 21v30H0z" />
      <path fill={paint('lake')} d="M0 398h768v171H0Z" />
      <path fill="#f6d3a9" opacity=".7" d="m207 403 209 1-141 3 98 4-64 2 81 2-119 2 94 3-42 3 24 2-137-2 95-5-44-1 23-6z" />
      {Array.from({ length: 29 }, (_, i) => <path key={i} stroke={i % 3 ? '#ede5d2' : '#333560'} opacity=".35" strokeWidth={1 + i % 2} d={`M${(i * 97) % 533} ${403 + (i * 29) % 82}h${11 + (i * 37) % 70}`} />)}
      <path fill="#1a2948" d="M1000 303 877 319 765 355 624 348 503 391l-102 17q197 11 285 10l314 44Z" />
      <g fill="#1a2948">
        {Array.from({ length: compact ? 24 : 51 }, (_, i) => {
          const x = 515 + i * (compact ? 22 : 10)
          return <use key={x} href={shape('fir')} transform={`translate(${x} ${398 - (x - 515) / 6}) scale(${.15 + (i * 13 % 7) * .045})`} />
        })}
      </g>
      {/* Observatory, copper ribs, brass chimney and the telescope. */}
      <g transform="translate(700 258)">
        <ellipse cy="76" rx="178" ry="91" fill={paint('light')} opacity={anyLit ? '.75' : '.22'} />
        {celebrate && (
          <ellipse cy="76" rx="205" ry="104" fill={paint('light')} data-window-glow="true" />
        )}
        <path d="M-165 113V70l55-35 50 19v62Z" fill="#64414a" />
        <path d="M-176 71l60-48 66 48H-76l-37-28-49 28Z" fill="#182943" />
        <path d="m-176 70 59-46 66 46" stroke="#e6ad6b" fill="none" strokeWidth="3" />
        <path d="M-165 72h94v41h-94Z" fill="#87534d" />
        <path d="M-93 0h186v120H-93Z" fill={paint('tower')} />
        <path d="M-93 19H93V0H-93ZM-93 84H93v7H-93Z" fill="#151a31" opacity=".65" />
        <path d="M-95 4h5v86h-5zm36 7h5v73h-5zm46 0h6v73h-6zm51 0h6v73h-6zm40 0h4v74h-4Z" fill="#d19772" opacity=".49" />
        <g fill="#ffe1a2">
          <path d="M-154 79h10v19h-10zM-135 79h10v19h-10zM-116 79h10v19h-10z" />
          {[-85,-43,8,54].map((x,i) => <use key={x} href={shape('arch')} transform={`translate(${x} 73) scale(${i === 0 ? .78 : 1} 1)`} />)}
        </g>
        <path d="M-32 121V86a15 15 0 0 1 30 0v35Z" fill="#14203a" />
        <path d="M-28 118V87a11 11 0 0 1 22 0v31Z" fill={celebrate ? '#fff2b8' : anyLit ? '#ffe4a0' : '#d89052'} />
        <path d="M-18 118V78M-28 89h22" stroke="#73443c" strokeWidth="2" />
        <path d="m-96-1a96 96 0 0 1 192 0Z" fill={paint('dome')} stroke="#132944" strokeWidth="5" />
        <g fill="none" strokeWidth="3">
          <path d="M-89 0Q-85-78-15-94M-67 0Q-65-83-6-95M-17 0Q-17-76-3-96M30 0Q23-80 6-95M73 0Q69-80 9-95" stroke="#122f4b" />
          <path d="M-96 0Q-97-81-12-96M-70 0Q-67-85-6-95M-20-5Q-20-82-2-96" stroke="#bfddcb" opacity=".7" />
          <path d="M-82-49q83 18 164 0M-95-16q93 10 189 0" stroke="#12314a" opacity=".5" />
        </g>
        <path d="M-66-1Q-62-80-14-96h32Q-14-72-17-1Z" fill="#0d1d36" />
        <path d="M-65-3Q-60-80-14-96H19Q-12-76-17-2" stroke="#dfac6b" fill="none" strokeWidth="4" />
        <g transform="translate(-36 -45) rotate(33)">
          <path d="M-170-15H-4V15h-166Z" fill="#122344" stroke="#071930" strokeWidth="5" />
          <path d="M-169-12H-4v5h-165z" fill="#7cbac0" />
          <path d="M-20-19h14v38h-14zM-63-17h8v34h-8zM-122-18h7v36h-7zM-170-23h14v46h-14Z" fill={paint('brass')} />
          <path d="M-171-21v42" stroke="#fbd594" strokeWidth="4" />
          <ellipse cx="-172" rx="5" ry="20" fill="#8eecff" />
          {(anyLit || evolution?.telescope_gleam) && <ellipse cx="-174" rx="54" ry="58" fill={paint('mist')} />}
          {evolution?.telescope_gleam && (
            <g data-observatory-telescope="true">
              <circle cx="-173" cy="-2" r="24" fill={paint('light')} opacity=".82" />
              <use href={shape('star')} transform="translate(-173 -2) scale(1.25)" fill="#fff8d6" />
            </g>
          )}
        </g>
        <path d="M-104-5H104V5H-104Z" fill={paint('brass')} />
        <path d="M-105 5h210v6h-210z" fill="#0f1c34" />
        <path d="M-92 13h184" stroke="#ffcb88" strokeWidth="1.5" />
        <path d="M-124 85h231v4h-231z" fill="#121932" />
        <g stroke="#18223a" strokeWidth="2" fill="none">
          <path d="M-114 87V75h82m31 0H99v12" />
          {[-103,-93,-83,-73,-63,-53,-43,9,19,29,39,49,59,69,79,89].map(x => <path key={x} d={`M${x} 76v10`} />)}
        </g>
      </g>
      <path d="M0 392q147 22 249 84l228-18q19-40 135-77c79-25 163-15 208-47s102-53 180-57v343H0Z" fill="#1e3451" />
      <path d="M386 521q-51-41 88-77t215-69l-1-9Q535 420 406 432l-176 44Z" fill="#36516b" opacity=".8" />
      <path d="M0 421q162-4 335 86l253-46c146-20 228-71 412-111v270H0Z" fill="#122540" />
      <path d="M666 373c-21 19-144 22-117 45 19 17 115 18 64 44-72 37-330 25-364 86-14 27 27 47 79 72h263c-146-31-230-60-182-78 58-22 225-43 258-77 56-57-133-36-98-61 24-13 98-15 124-31Z" fill={paint('path')} />
      <g stroke="#e9c08a" strokeOpacity=".46" fill="none">
        <path d="M666 373c-21 19-144 22-117 45 19 17 115 18 64 44-72 37-330 25-364 86" strokeWidth="2" />
        <path d="m312 521 84 8m-138 26 140 4m49-67 48 9m99-32 37 4m-60-46 21-4m17-33 10 1" strokeWidth="3" />
      </g>
      {evolution?.lighthouse && (
        <g data-observatory-lighthouse="true" transform="translate(116 392)">
          <path d="M0-52L175-96L175-14Z" fill={paint('beam')} />
          <path d="M-9 0L-6-48H6L9 0Z" fill="#172642" />
          <path d="M-8-48H8L5-58H-5Z" fill="#0f1c34" />
          <circle cy="-52" r="16" fill={paint('light')} />
          <circle cy="-52" r="3" fill="#fff9d6" />
        </g>
      )}
      {[[214,555,1.64],[460,555,1.32],[386,509,1.10],[609,501,.93],[681,454,.87],[540,429,.66],[587,391,.55],[650,378,.51]].map(([x,y,z], idx) =>
        <use key={x} href={shape(idx < litLanternCount ? 'lanternLit' : 'lanternDim')} transform={`translate(${x} ${y}) scale(${z})`} />)}
      {evolution?.fireflies && (
        <g data-observatory-fireflies="true">
          {[[132,462],[168,488],[248,476],[316,444],[358,492],[422,456],[492,472],[546,496],[636,474]].map(([fx, fy]) => (
            <g key={`ff-${fx}`}>
              <circle cx={fx} cy={fy} r="9" fill={paint('light')} opacity=".72" />
              <circle cx={fx} cy={fy} r="2.1" fill="#fff6bf" />
            </g>
          ))}
        </g>
      )}
      <g fill="#102440">
        {[[42,505,1.6],[118,500,1.16],[172,516,.8],[810,452,1.24],[852,453,1.91],[905,440,1.47],[977,400,2.45]].map(([x,y,z]) =>
          <use key={x} href={shape('fir')} transform={`translate(${x} ${y}) scale(${z})`} />)}
      </g>
      <g fill="#08182e">
        <path d="M0 467q121 1 288 153H0ZM515 620q174-51 204-106t281-111v217Z" />
        {[[16,530,3.63],[98,545,1.88],[152,571,1.41],[209,621,1.25],[681,575,.77],[733,558,1.28],[796,550,1.62],[887,545,2.55],[935,558,1.48],[990,540,3.68]].map(([x,y,z]) =>
          <use key={x} href={shape('fir')} transform={`translate(${x} ${y}) scale(${z})`} />)}
      </g>
      <g fill="#ffe2a1">
        {Array.from({ length: 22 },(_,i) => <circle key={i} cx={(i*179.3+28)%990} cy={469+(i*47.4)%135} r={1 + (i%4)*.41} opacity={.28+(i%6)*.1} />)}
      </g>
    </svg>
  )
}
