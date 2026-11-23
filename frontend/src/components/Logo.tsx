// The Who AI Knows logo, from the brand files (atelier-workspace/whoaiknows/brand,
// 2026-11-18, round 4): `Logo` is the lockup, the bare question mark beside the
// name set plainly (the tile and the ring-and-dot o's were dropped by the author),
// `LogoMark` the question mark alone (mark.svg). Both are real outlines in currentColor, so they need no
// font and take the ink of whatever they sit in. The mark is a question mark
// drawn from the product's own result marks — the open ring (not mentioned)
// and the filled dot (named). The wordmark is General Sans 500 as the font
// draws it. Never redrawn, recoloured teal,
// or set in another face; smallest sizes are 20px tall (lockup), 16px (mark).

// `markLast` sets the name first and the question mark after it. Only the
// footer's large sign-off uses it (author, 2026-11-24); the lockup everywhere
// else keeps the mark first.
export function Logo({ className, title = 'Who AI Knows', markLast = false }: { className?: string; title?: string; markLast?: boolean }) {
  return (
    <svg className={className} viewBox="0 -785.7 7308.41 933.4" fill="currentColor" role={title ? 'img' : undefined} aria-label={title || undefined} aria-hidden={title ? undefined : true} xmlns="http://www.w3.org/2000/svg">
      <g transform={`translate(${markLast ? 6375.41 : 0} -785.7) scale(14.5844)`}><path d="M12 20.25A20 20 0 1 1 32 40.25L32 28.25A8 8 0 1 0 24 20.25ZM22 54.25a10 10 0 1 0 20 0a10 10 0 1 0 -20 0Z"/></g><g transform={`translate(${markLast ? 0 : 1025.41} 0)`}><g transform="scale(1 -1)">
<path data-char="W" transform="translate(0 0)" d="M625 0 473 563 320 0H207L20 718H128L266 165L417 718H531L680 164L818 718H926L739 0Z"/>
<path data-char="h" transform="translate(932 0)" d="M171 299V0H70V718H171V445Q229 540 333 540Q416 540 465.0 488.5Q514 437 514 343V0H413V309Q413 378 383.5 414.5Q354 451 298 451Q245 451 208.0 409.5Q171 368 171 299Z"/>
<path data-char="o" transform="translate(1496 0)" d="M478.0 68.5Q404 -10 292.0 -10.0Q180 -10 106.0 68.5Q32 147 32.0 265.0Q32 383 106.0 461.5Q180 540 292.0 540.0Q404 540 478.0 461.5Q552 383 552.0 265.0Q552 147 478.0 68.5ZM181.0 129.5Q225 79 292.0 79.0Q359 79 403.5 129.5Q448 180 448.0 265.0Q448 350 403.5 400.0Q359 450 292.0 450.0Q225 450 181.0 400.0Q137 350 137.0 265.0Q137 180 181.0 129.5Z"/>
<path data-char="A" transform="translate(2192 0)" d="M572 0 507 178H197L131 0H20L295 718H416L689 0ZM353 598 230 267H474Z"/>
<path data-char="I" transform="translate(2888 0)" d="M188 0H78V718H188Z"/>
<path data-char="K" transform="translate(3265 0)" d="M188 0H78V718H188V386L492 718H619L299 366L627 0H489L188 333Z"/>
<path data-char="n" transform="translate(3897 0)" d="M171 299V0H70V530H164V442Q224 540 333 540Q416 540 465.0 488.5Q514 437 514 343V0H413V309Q413 378 383.5 414.5Q354 451 298 451Q245 451 208.0 409.5Q171 368 171 299Z"/>
<path data-char="o" transform="translate(4461 0)" d="M478.0 68.5Q404 -10 292.0 -10.0Q180 -10 106.0 68.5Q32 147 32.0 265.0Q32 383 106.0 461.5Q180 540 292.0 540.0Q404 540 478.0 461.5Q552 383 552.0 265.0Q552 147 478.0 68.5ZM181.0 129.5Q225 79 292.0 79.0Q359 79 403.5 129.5Q448 180 448.0 265.0Q448 350 403.5 400.0Q359 450 292.0 450.0Q225 450 181.0 400.0Q137 350 137.0 265.0Q137 180 181.0 129.5Z"/>
<path data-char="w" transform="translate(5032 0)" d="M508 0 388 394 267 0H165L12 530H111L218 144L338 530H438L556 143L663 530H763L609 0Z"/>
<path data-char="s" transform="translate(5793 0)" d="M490 158Q490 80 431.5 35.0Q373 -10 268 -10Q164 -10 103.5 38.5Q43 87 35 173H132Q135 124 172.0 95.0Q209 66 270 66Q325 66 356.5 85.0Q388 104 388 141Q388 173 366.5 190.0Q345 207 295 217L209 233Q56 263 56 382Q56 452 112.0 496.0Q168 540 260 540Q355 540 415.0 492.5Q475 445 482 363H385Q381 411 348.0 437.5Q315 464 261 464Q212 464 183.0 444.5Q154 425 154 391Q154 359 175.0 342.0Q196 325 245 316L335 299Q490 271 490 158Z"/>
</g></g>
    </svg>
  )
}

export function LogoMark({ className }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 64 64" fill="currentColor" aria-hidden="true" xmlns="http://www.w3.org/2000/svg">
      <path d="M12 20.25A20 20 0 1 1 32 40.25L32 28.25A8 8 0 1 0 24 20.25ZM22 54.25a10 10 0 1 0 20 0a10 10 0 1 0 -20 0Z"/>
    </svg>
  )
}
