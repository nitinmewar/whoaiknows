// The Who AI Knows logo, from the brand files (atelier-workspace/whoaiknows/brand,
// 2026-10-02): `Logo` is the lockup with the mark on its tile (logo-tile.svg:
// the question mark knocked out of a rounded square, the author's call),
// `LogoMark` the question mark alone (mark.svg). Both are real outlines in currentColor, so they need no
// font and take the ink of whatever they sit in. The mark is a question mark
// drawn from the product's own result marks — the open ring (not mentioned)
// and the filled dot (named) — and the wordmark repeats the pair: the o of
// "Who" is the ring, the o of "Knows" the dot. Never redrawn, recoloured teal,
// or set in another face; smallest sizes are 20px tall (lockup), 16px (mark).

export function Logo({ className, title = 'Who AI Knows' }: { className?: string; title?: string }) {
  return (
    <svg className={className} viewBox="0 0 8010.7 1201.2" fill="currentColor" role={title ? 'img' : undefined} aria-label={title || undefined} aria-hidden={title ? undefined : true} xmlns="http://www.w3.org/2000/svg">
      <path fillRule="evenodd" d="M225.23 0H975.98A225.23 225.23 0 0 1 1201.2 225.23V975.98A225.23 225.23 0 0 1 975.98 1201.2H225.23A225.23 225.23 0 0 1 0 975.98V225.23A225.23 225.23 0 0 1 225.23 0ZM352.85 455.05C352.85 318.22 463.77 207.3 600.6 207.3C737.43 207.3 848.35 318.22 848.35 455.05C848.35 591.88 737.43 702.8 600.6 702.8V554.15C655.33 554.15 699.7 509.78 699.7 455.05C699.7 400.32 655.33 355.95 600.6 355.95C545.87 355.95 501.5 400.32 501.5 455.05H352.85ZM476.73 876.22C476.73 944.63 532.19 1000.09 600.6 1000.09C669.01 1000.09 724.47 944.63 724.47 876.22C724.47 807.81 669.01 752.35 600.6 752.35C532.19 752.35 476.73 807.81 476.73 876.22Z"/><g transform="translate(1685.7 954.6)"><g transform="scale(1 -1)">
<path transform="translate(0 0)" d="M625 0 473 563 320 0H207L20 718H128L266 165L417 718H531L680 164L818 718H926L739 0Z"/>
<path transform="translate(916 0)" d="M171 299V0H70V718H171V445Q229 540 333 540Q416 540 465.0 488.5Q514 437 514 343V0H413V309Q413 378 383.5 414.5Q354 451 298 451Q245 451 208.0 409.5Q171 368 171 299Z"/>
<path transform="translate(1485 0)" d="M17 265A275 275 0 1 1 567 265A275 275 0 1 1 17 265ZM118 265A174 174 0 1 0 466 265A174 174 0 1 0 118 265Z"/>
<path transform="translate(2247 0)" d="M572 0 507 178H197L131 0H20L295 718H416L689 0ZM353 598 230 267H474Z"/>
<path transform="translate(2940 0)" d="M188 0H78V718H188Z"/>
<path transform="translate(3312 0)" d="M188 0H78V718H188V386L492 718H619L299 366L627 0H489L188 333Z"/>
<path transform="translate(3911 0)" d="M171 299V0H70V530H164V442Q224 540 333 540Q416 540 465.0 488.5Q514 437 514 343V0H413V309Q413 378 383.5 414.5Q354 451 298 451Q245 451 208.0 409.5Q171 368 171 299Z"/>
<path transform="translate(4475 0)" d="M22 265A270 270 0 1 1 562 265A270 270 0 1 1 22 265Z"/>
<path transform="translate(5063 0)" d="M508 0 388 394 267 0H165L12 530H111L218 144L338 530H438L556 143L663 530H763L609 0Z"/>
<path transform="translate(5835 0)" d="M490 158Q490 80 431.5 35.0Q373 -10 268 -10Q164 -10 103.5 38.5Q43 87 35 173H132Q135 124 172.0 95.0Q209 66 270 66Q325 66 356.5 85.0Q388 104 388 141Q388 173 366.5 190.0Q345 207 295 217L209 233Q56 263 56 382Q56 452 112.0 496.0Q168 540 260 540Q355 540 415.0 492.5Q475 445 482 363H385Q381 411 348.0 437.5Q315 464 261 464Q212 464 183.0 444.5Q154 425 154 391Q154 359 175.0 342.0Q196 325 245 316L335 299Q490 271 490 158Z"/>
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
