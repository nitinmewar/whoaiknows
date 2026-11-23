import { useEffect, type CSSProperties } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { PLANS, PICK, amount, period, rememberPlan } from '../plan'
import { allEngines, engineLabel } from '../api'
import { useSession } from '../session'
import { SiteFooter, SiteHeader } from '../components/PublicChrome'
import { RIVAL_PRICE } from './landing-rivals'
import '@fontsource/ibm-plex-mono/latin-400.css'
import './fonts.css'
import './landing.css'

// The v8 landing, ported from atelier-workspace/whoaiknows/v8/site/real.html.
// The markup and every class name are the design's. The header and footer are
// PublicChrome's, shared with every public route; PublicShell in App.tsx
// renders neither on this route, and the landing is the page's only <main>.
//
// Paid-only since the free rating closed (spec/40 §5, #162): the page's two
// actions are the plan buttons and a real report. Every price, cap and engine
// count is read from plan.ts and api.ts; the screens show a sample business
// (heronboard.com), said once under the fold's capture.

// The five assistants' marks (svgl / simple-icons). Raw markup: it is
// aria-hidden and static, and a hundred gradient stops hand-converted to JSX
// buy nothing.
const SPRITE = `<symbol id="b-chatgpt" viewBox="0 0 256 260"><path d="M239.184 106.203a64.716 64.716 0 0 0-5.576-53.103C219.452 28.459 191 15.784 163.213 21.74A65.586 65.586 0 0 0 52.096 45.22a64.716 64.716 0 0 0-43.23 31.36c-14.31 24.602-11.061 55.634 8.033 76.74a64.665 64.665 0 0 0 5.525 53.102c14.174 24.65 42.644 37.324 70.446 31.36a64.72 64.72 0 0 0 48.754 21.744c28.481.025 53.714-18.361 62.414-45.481a64.767 64.767 0 0 0 43.229-31.36c14.137-24.558 10.875-55.423-8.083-76.483Zm-97.56 136.338a48.397 48.397 0 0 1-31.105-11.255l1.535-.87 51.67-29.825a8.595 8.595 0 0 0 4.247-7.367v-72.85l21.845 12.636c.218.111.37.32.409.563v60.367c-.056 26.818-21.783 48.545-48.601 48.601Zm-104.466-44.61a48.345 48.345 0 0 1-5.781-32.589l1.534.921 51.722 29.826a8.339 8.339 0 0 0 8.441 0l63.181-36.425v25.221a.87.87 0 0 1-.358.665l-52.335 30.184c-23.257 13.398-52.97 5.431-66.404-17.803ZM23.549 85.38a48.499 48.499 0 0 1 25.58-21.333v61.39a8.288 8.288 0 0 0 4.195 7.316l62.874 36.272-21.845 12.636a.819.819 0 0 1-.767 0L41.353 151.53c-23.211-13.454-31.171-43.144-17.804-66.405v.256Zm179.466 41.695-63.08-36.63L161.73 77.86a.819.819 0 0 1 .768 0l52.233 30.184a48.6 48.6 0 0 1-7.316 87.635v-61.391a8.544 8.544 0 0 0-4.4-7.213Zm21.742-32.69-1.535-.922-51.619-30.081a8.39 8.39 0 0 0-8.492 0L99.98 99.808V74.587a.716.716 0 0 1 .307-.665l52.233-30.133a48.652 48.652 0 0 1 72.236 50.391v.205ZM88.061 139.097l-21.845-12.585a.87.87 0 0 1-.41-.614V65.685a48.652 48.652 0 0 1 79.757-37.346l-1.535.87-51.67 29.825a8.595 8.595 0 0 0-4.246 7.367l-.051 72.697Zm11.868-25.58 28.138-16.217 28.188 16.218v32.434l-28.086 16.218-28.188-16.218-.052-32.434Z"/></symbol>
<symbol id="b-gemini" viewBox="0 0 296 298"><mask id="gemini-a" width="296" height="298" x="0" y="0" maskUnits="userSpaceOnUse" style="mask-type:alpha"><path fill="#3186FF" d="M141.201 4.886c2.282-6.17 11.042-6.071 13.184.148l5.985 17.37a184.004 184.004 0 0 0 111.257 113.049l19.304 6.997c6.143 2.227 6.156 10.91.02 13.155l-19.35 7.082a184.001 184.001 0 0 0-109.495 109.385l-7.573 20.629c-2.241 6.105-10.869 6.121-13.133.025l-7.908-21.296a184 184 0 0 0-109.02-108.658l-19.698-7.239c-6.102-2.243-6.118-10.867-.025-13.132l20.083-7.467A183.998 183.998 0 0 0 133.291 26.28l7.91-21.394Z"/></mask><g mask="url(#gemini-a)"><g filter="url(#gemini-b)"><ellipse cx="163" cy="149" fill="#3689FF" rx="196" ry="159"/></g><g filter="url(#gemini-c)"><ellipse cx="33.5" cy="142.5" fill="#F6C013" rx="68.5" ry="72.5"/></g><g filter="url(#gemini-d)"><ellipse cx="19.5" cy="148.5" fill="#F6C013" rx="68.5" ry="72.5"/></g><g filter="url(#gemini-e)"><path fill="#FA4340" d="M194 10.5C172 82.5 65.5 134.333 22.5 135L144-66l50 76.5Z"/></g><g filter="url(#gemini-f)"><path fill="#FA4340" d="M190.5-12.5C168.5 59.5 62 111.333 19 112L140.5-89l50 76.5Z"/></g><g filter="url(#gemini-g)"><path fill="#14BB69" d="M194.5 279.5C172.5 207.5 66 155.667 23 155l121.5 201 50-76.5Z"/></g><g filter="url(#gemini-h)"><path fill="#14BB69" d="M196.5 320.5C174.5 248.5 68 196.667 25 196l121.5 201 50-76.5Z"/></g></g><defs><filter id="gemini-b" width="464" height="390" x="-69" y="-46" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="18"/></filter><filter id="gemini-c" width="265" height="273" x="-99" y="6" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-d" width="265" height="273" x="-113" y="12" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-e" width="299.5" height="329" x="-41.5" y="-130" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-f" width="299.5" height="329" x="-45" y="-153" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-g" width="299.5" height="329" x="-41" y="91" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-h" width="299.5" height="329" x="-39" y="132" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter></defs></symbol>
<symbol id="b-perplexity" viewBox="0 0 24 24"><path fill="#20808D" d="M22.398 7.09h-2.31V.068l-7.51 6.354V.158h-1.156v6.196L4.49 0v7.09H1.602v10.397H4.49V24l6.933-6.36v6.201h1.155v-6.047l6.932 6.181v-6.488h2.888zm-3.466-4.531v4.53h-5.355zm-13.286.067l4.869 4.464h-4.87zM2.758 16.332V8.245h7.847L4.49 14.36v1.972zm2.888 5.04v-6.534l5.776-5.776v7.011zm12.708.025l-5.776-5.15V9.061l5.776 5.776zm2.889-5.065H19.51V14.36l-6.115-6.115h7.848z"/></symbol>
<symbol id="b-claude" viewBox="0 0 256 257"><path fill="#D97757" d="m50.228 170.321 50.357-28.257.843-2.463-.843-1.361h-2.462l-8.426-.518-28.775-.778-24.952-1.037-24.175-1.296-6.092-1.297L0 125.796l.583-3.759 5.12-3.434 7.324.648 16.202 1.101 24.304 1.685 17.629 1.037 26.118 2.722h4.148l.583-1.685-1.426-1.037-1.101-1.037-25.147-17.045-27.22-18.017-14.258-10.37-7.713-5.25-3.888-4.925-1.685-10.758 7-7.713 9.397.649 2.398.648 9.527 7.323 20.35 15.75L94.817 91.9l3.889 3.24 1.555-1.102.195-.777-1.75-2.917-14.453-26.118-15.425-26.572-6.87-11.018-1.814-6.61c-.648-2.723-1.102-4.991-1.102-7.778l7.972-10.823L71.42 0 82.05 1.426l4.472 3.888 6.61 15.101 10.694 23.786 16.591 32.34 4.861 9.592 2.592 8.879.973 2.722h1.685v-1.556l1.36-18.211 2.528-22.36 2.463-28.776.843-8.1 4.018-9.722 7.971-5.25 6.222 2.981 5.12 7.324-.713 4.73-3.046 19.768-5.962 30.98-3.889 20.739h2.268l2.593-2.593 10.499-13.934 17.628-22.036 7.778-8.749 9.073-9.657 5.833-4.601h11.018l8.1 12.055-3.628 12.443-11.342 14.388-9.398 12.184-13.48 18.147-8.426 14.518.778 1.166 2.01-.194 30.46-6.481 16.462-2.982 19.637-3.37 8.88 4.148.971 4.213-3.5 8.62-20.998 5.184-24.628 4.926-36.682 8.685-.454.324.519.648 16.526 1.555 7.065.389h17.304l32.21 2.398 8.426 5.574 5.055 6.805-.843 5.184-12.962 6.611-17.498-4.148-40.83-9.721-14-3.5h-1.944v1.167l11.666 11.406 21.387 19.314 26.767 24.887 1.36 6.157-3.434 4.86-3.63-.518-23.526-17.693-9.073-7.972-20.545-17.304h-1.36v1.814l4.73 6.935 25.017 37.59 1.296 11.536-1.814 3.76-6.481 2.268-7.13-1.297-14.647-20.544-15.1-23.138-12.185-20.739-1.49.843-7.194 77.448-3.37 3.953-7.778 2.981-6.48-4.925-3.436-7.972 3.435-15.749 4.148-20.544 3.37-16.333 3.046-20.285 1.815-6.74-.13-.454-1.49.194-15.295 20.999-23.267 31.433-18.406 19.702-4.407 1.75-7.648-3.954.713-7.064 4.277-6.286 25.47-32.405 15.36-20.092 9.917-11.6-.065-1.686h-.583L44.07 198.125l-12.055 1.555-5.185-4.86.648-7.972 2.463-2.593 20.35-13.999-.064.065Z"/></symbol>
<symbol id="b-google" viewBox="0 0 268.152 273.883"><defs><linearGradient id="google-a"><stop offset="0" stop-color="#0fbc5c"/><stop offset="1" stop-color="#0cba65"/></linearGradient><linearGradient id="google-g"><stop offset=".231" stop-color="#0fbc5f"/><stop offset=".312" stop-color="#0fbc5f"/><stop offset=".366" stop-color="#0fbc5e"/><stop offset=".458" stop-color="#0fbc5d"/><stop offset=".54" stop-color="#12bc58"/><stop offset=".699" stop-color="#28bf3c"/><stop offset=".771" stop-color="#38c02b"/><stop offset=".861" stop-color="#52c218"/><stop offset=".915" stop-color="#67c30f"/><stop offset="1" stop-color="#86c504"/></linearGradient><linearGradient id="google-h"><stop offset=".142" stop-color="#1abd4d"/><stop offset=".248" stop-color="#6ec30d"/><stop offset=".312" stop-color="#8ac502"/><stop offset=".366" stop-color="#a2c600"/><stop offset=".446" stop-color="#c8c903"/><stop offset=".54" stop-color="#ebcb03"/><stop offset=".616" stop-color="#f7cd07"/><stop offset=".699" stop-color="#fdcd04"/><stop offset=".771" stop-color="#fdce05"/><stop offset=".861" stop-color="#ffce0a"/></linearGradient><linearGradient id="google-f"><stop offset=".316" stop-color="#ff4c3c"/><stop offset=".604" stop-color="#ff692c"/><stop offset=".727" stop-color="#ff7825"/><stop offset=".885" stop-color="#ff8d1b"/><stop offset="1" stop-color="#ff9f13"/></linearGradient><linearGradient id="google-b"><stop offset=".231" stop-color="#ff4541"/><stop offset=".312" stop-color="#ff4540"/><stop offset=".458" stop-color="#ff4640"/><stop offset=".54" stop-color="#ff473f"/><stop offset=".699" stop-color="#ff5138"/><stop offset=".771" stop-color="#ff5b33"/><stop offset=".861" stop-color="#ff6c29"/><stop offset="1" stop-color="#ff8c18"/></linearGradient><linearGradient id="google-d"><stop offset=".408" stop-color="#fb4e5a"/><stop offset="1" stop-color="#ff4540"/></linearGradient><linearGradient id="google-c"><stop offset=".132" stop-color="#0cba65"/><stop offset=".21" stop-color="#0bb86d"/><stop offset=".297" stop-color="#09b479"/><stop offset=".396" stop-color="#08ad93"/><stop offset=".477" stop-color="#0aa6a9"/><stop offset=".568" stop-color="#0d9cc6"/><stop offset=".667" stop-color="#1893dd"/><stop offset=".769" stop-color="#258bf1"/><stop offset=".859" stop-color="#3086ff"/></linearGradient><linearGradient id="google-e"><stop offset=".366" stop-color="#ff4e3a"/><stop offset=".458" stop-color="#ff8a1b"/><stop offset=".54" stop-color="#ffa312"/><stop offset=".616" stop-color="#ffb60c"/><stop offset=".771" stop-color="#ffcd0a"/><stop offset=".861" stop-color="#fecf0a"/><stop offset=".915" stop-color="#fecf08"/><stop offset="1" stop-color="#fdcd01"/></linearGradient><linearGradient xlink:href="#google-a" id="google-s" x1="219.7" x2="254.467" y1="329.535" y2="329.535" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-b" id="google-m" cx="109.627" cy="135.862" r="71.46" fx="109.627" fy="135.862" gradientTransform="matrix(-1.93688 1.043 1.45573 2.55542 290.525 -400.634)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-c" id="google-n" cx="45.259" cy="279.274" r="71.46" fx="45.259" fy="279.274" gradientTransform="matrix(-3.5126 -4.45809 -1.69255 1.26062 870.8 191.554)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-d" id="google-l" cx="304.017" cy="118.009" r="47.854" fx="304.017" fy="118.009" gradientTransform="matrix(2.06435 0 0 2.59204 -297.679 -151.747)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-e" id="google-o" cx="181.001" cy="177.201" r="71.46" fx="181.001" fy="177.201" gradientTransform="matrix(-.24858 2.08314 2.96249 .33417 -255.146 -331.164)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-f" id="google-p" cx="207.673" cy="108.097" r="41.102" fx="207.673" fy="108.097" gradientTransform="matrix(-1.2492 1.34326 -3.89684 -3.4257 880.501 194.905)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-g" id="google-r" cx="109.627" cy="135.862" r="71.46" fx="109.627" fy="135.862" gradientTransform="matrix(-1.93688 -1.043 1.45573 -2.55542 290.525 838.683)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-h" id="google-j" cx="154.87" cy="145.969" r="71.46" fx="154.87" fy="145.969" gradientTransform="matrix(-.0814 -1.93722 2.92674 -.11625 -215.135 632.86)" gradientUnits="userSpaceOnUse"/><filter id="google-q" width="1.097" height="1.116" x="-.048" y="-.058" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation="1.701"/></filter><filter id="google-k" width="1.033" height="1.02" x="-.017" y="-.01" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation=".242"/></filter><clipPath id="google-i" clipPathUnits="userSpaceOnUse"><path d="M371.378 193.24H237.083v53.438h77.167c-1.241 7.563-4.026 15.003-8.105 21.786-4.674 7.773-10.451 13.69-16.373 18.196-17.74 13.498-38.42 16.258-52.783 16.258-36.283 0-67.283-23.286-79.285-54.928-.484-1.149-.805-2.335-1.197-3.507a81.115 81.115 0 0 1-4.101-25.448c0-9.226 1.569-18.057 4.43-26.398 11.285-32.897 42.985-57.467 80.179-57.467 7.481 0 14.685.884 21.517 2.648a77.668 77.668 0 0 1 33.425 18.25l40.834-39.712c-24.839-22.616-57.219-36.32-95.844-36.32-30.878 0-59.386 9.553-82.748 25.7-18.945 13.093-34.483 30.625-44.97 50.985-9.753 18.879-15.094 39.8-15.094 62.294 0 22.495 5.35 43.633 15.103 62.337v.126c10.302 19.857 25.368 36.954 43.678 49.988 15.997 11.386 44.68 26.551 84.031 26.551 22.63 0 42.687-4.051 60.375-11.644 12.76-5.478 24.065-12.622 34.301-21.804 13.525-12.132 24.117-27.139 31.347-44.404 7.23-17.265 11.097-36.79 11.097-57.957 0-9.858-.998-19.87-2.689-28.968Z"/></clipPath></defs><g clip-path="url(#google-i)" transform="matrix(.95792 0 0 .98525 -90.174 -78.856)"><path fill="url(#google-j)" d="M92.076 219.958c.148 22.14 6.501 44.983 16.117 63.424v.127c6.949 13.392 16.445 23.97 27.26 34.452l65.327-23.67c-12.36-6.235-14.246-10.055-23.105-17.026-9.054-9.066-15.802-19.473-20.004-31.677h-.17l.17-.127c-2.765-8.058-3.037-16.613-3.14-25.503Z" filter="url(#google-k)"/><path fill="url(#google-l)" d="M237.083 79.025c-6.456 22.526-3.988 44.421 0 57.161 7.457.006 14.64.888 21.45 2.647a77.662 77.662 0 0 1 33.424 18.25l41.88-40.726c-24.81-22.59-54.667-37.297-96.754-37.332Z" filter="url(#google-k)"/><path fill="url(#google-m)" d="M236.943 78.847c-31.67 0-60.91 9.798-84.871 26.359a145.533 145.533 0 0 0-24.332 21.15c-1.904 17.744 14.257 39.551 46.262 39.37 15.528-17.936 38.495-29.542 64.056-29.542l.07.002-1.044-57.335c-.048 0-.093-.004-.14-.004Z" filter="url(#google-k)"/><path fill="url(#google-n)" d="m341.475 226.379-28.268 19.285c-1.24 7.562-4.028 15.002-8.107 21.786-4.674 7.772-10.45 13.69-16.373 18.196-17.702 13.47-38.328 16.244-52.687 16.255-14.842 25.102-17.444 37.675 1.043 57.934 22.877-.016 43.157-4.117 61.046-11.796 12.931-5.551 24.388-12.792 34.761-22.097 13.706-12.295 24.442-27.503 31.769-45 7.327-17.497 11.245-37.282 11.245-58.734Z" filter="url(#google-k)"/><path fill="#3086ff" d="M234.996 191.21v57.498h136.006c1.196-7.874 5.152-18.064 5.152-26.5 0-9.858-.996-21.899-2.687-30.998Z" filter="url(#google-k)"/><path fill="url(#google-o)" d="M128.39 124.327c-8.394 9.119-15.564 19.326-21.249 30.364-9.753 18.879-15.094 41.83-15.094 64.324 0 .317.026.627.029.944 4.32 8.224 59.666 6.649 62.456 0-.004-.31-.039-.613-.039-.924 0-9.226 1.57-16.026 4.43-24.367 3.53-10.289 9.056-19.763 16.123-27.926 1.602-2.031 5.875-6.397 7.121-9.016.475-.997-.862-1.557-.937-1.908-.083-.393-1.876-.077-2.277-.37-1.275-.929-3.8-1.414-5.334-1.845-3.277-.921-8.708-2.953-11.725-5.06-9.536-6.658-24.417-14.612-33.505-24.216Z" filter="url(#google-k)"/><path fill="url(#google-p)" d="M162.099 155.857c22.112 13.301 28.471-6.714 43.173-12.977l-25.574-52.664a144.74 144.74 0 0 0-26.543 14.504c-12.316 8.512-23.192 18.9-32.176 30.72Z" filter="url(#google-q)"/><path fill="url(#google-r)" d="M171.099 290.222c-29.683 10.641-34.33 11.023-37.062 29.29a144.806 144.806 0 0 0 16.792 13.984c15.996 11.386 46.766 26.551 86.118 26.551.046 0 .09-.004.137-.004v-59.157l-.094.002c-14.736 0-26.512-3.843-38.585-10.527-2.977-1.648-8.378 2.777-11.123.799-3.786-2.729-12.9 2.35-16.183-.938Z" filter="url(#google-k)"/><path fill="url(#google-s)" d="M219.7 299.023v59.996c5.506.64 11.236 1.028 17.247 1.028 6.026 0 11.855-.307 17.52-.872v-59.748a105.119 105.119 0 0 1-17.477 1.461c-5.932 0-11.7-.686-17.29-1.865Z" filter="url(#google-k)" opacity=".5"/></g></symbol>`

// The one real run on the page: the stored rating behind REPORT, dated
// 19 October 2026. A stored rating never changes, so its counts are written
// here; if REPORT ever points at another rating, these go with it.
const REPORT = '/r/usersnap-com-9ff6426c'
const REAL: [string, number][] = [['Productboard', 30], ['UserVoice', 18], ['Canny', 17], ['Aha!', 16], ['Dovetail', 13], ['usersnap.com', 4]]

const [INDIE, , COMPANY] = PLANS
const ENGINE_COUNT = Object.keys(engineLabel).length
const FOR: Record<string, string> = {
  indie: 'For one product. Asked again every Monday, with the fixes written for you.',
  starter: 'For a product with more than one kind of buyer, and more of their questions.',
  company: 'For a company, and the rivals taking its answers.',
}

// Prerendered in Node at build time (scripts/prerender.mjs), where there is no
// window: a media query nobody can answer is answered "no".
const reduced = () => typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches

export default function Landing() {
  const session = useSession()
  // Signed out, a plan button opens the sign-up form with the pick in the URL.
  // Signed in, the account exists, so the pick goes straight to Billing.
  const planHref = (key: string) => (session ? '/app/billing' : `/signup?plan=${key}`)

  // Motion is additive (CLAUDE.md): everything is readable at rest, and each
  // piece that waits for the viewport also arrives on a timer, so a throttled
  // tab or a screenshot never leaves the score line undrawn.
  useEffect(() => {
    if (!('IntersectionObserver' in window) || reduced()) return
    const root = document.querySelector('.wk-landing')
    if (!root) return
    const climb = root.querySelector('.climb')
    const pieces = Array.from(root.querySelectorAll('.c-answer, .tk-ask ul, .cmp tr.us, .fit-grid'))
    const arrive = (el: Element) => { el.classList.remove('is-wait'); el.classList.add(el === climb ? 'is-in' : 'in') }
    const io = new IntersectionObserver((es) => es.forEach((e) => {
      if (e.isIntersecting) { arrive(e.target); io.unobserve(e.target) }
    }), { threshold: 0.35 })
    climb?.classList.add('is-wait')
    pieces.forEach((el) => el.classList.add('rv'))
    const all = climb ? [climb, ...pieces] : pieces
    all.forEach((el) => io.observe(el))
    const late = window.setTimeout(() => all.forEach(arrive), 4000)
    return () => { io.disconnect(); clearTimeout(late); all.forEach((el) => el.classList.remove('rv', 'in', 'is-wait', 'is-in')) }
  }, [])

  return (
    <div className="wk-landing">
      <svg width="0" height="0" style={{ position: 'absolute' }} aria-hidden="true" focusable="false"><defs dangerouslySetInnerHTML={{ __html: SPRITE }} /></svg>
      <a className="skip" href="#main">Skip to content</a>

      <SiteHeader session={session} onLanding />

      <main id="main">

      <section className="fold" id="top" aria-labelledby="fold-h">
        <div className="wrap">
          <div className="head hero">
            <p className="kicker">Weekly AI visibility report, with the fixes written</p>
            <h1 id="fold-h" data-display="product-led fold: the capture below is the picture">When buyers ask AI who to choose, <em>be in the answer.</em></h1>
            <p className="cta-row"><a className="btn btn-ink" href="#pricing">See plans, from {amount(INDIE.price)} a month</a><RouterLink className="btn btn-line" to={REPORT}>See a real report</RouterLink></p>
          </div>
          <figure className="frame frame-full" data-render="product"><picture><source media="(max-width: 700px)" srcSet="/landing/m-stand-fold.webp" width={350} height={497} /><img src="/landing/f-overview.webp" width={1376} height={768} fetchPriority="high" alt="The Who AI Knows Overview for heronboard.com: score 66 of 100, sometimes named; recommended 14 of 50, named 22 of 50, cited 12 of 50; Heronboard wins comparison and roadmap queries but loses every feature-voting query to Ridgevote." /></picture></figure>
          <p className="sample">The screens on this page show a sample business, heronboard.com, feedback boards, a public roadmap and a changelog for small software teams.</p>
        </div>
      </section>


      <div className="engines" aria-label="The five AI assistants we ask">
        <div className="wrap">
          <p className="eng-label">We ask the same five assistants, every question, every week</p>
          <ul>
            <li><svg aria-hidden="true"><use href="#b-chatgpt"/></svg>ChatGPT</li>
            <li><svg aria-hidden="true"><use href="#b-gemini"/></svg>Gemini</li>
            <li><svg aria-hidden="true"><use href="#b-perplexity"/></svg>Perplexity</li>
            <li><svg aria-hidden="true"><use href="#b-claude"/></svg>Claude</li>
            <li><svg aria-hidden="true"><use href="#b-google"/></svg>Google AI Overviews</li>
          </ul>
        </div>
      </div>


      <section className="real" id="real" aria-labelledby="real-h">
        <div className="wrap">
          <div className="stage st-ink real-stage">
            <div className="real-say">
              <p className="kicker">A real report</p>
              <h2 id="real-h">Usersnap is named in 4 of 40 answers. Productboard is in 30.</h2>
              <p className="sub">Ten questions a Usersnap buyer would ask, put to the assistants on 19 October 2026.</p>
              <p className="cta-row"><RouterLink className="btn btn-paper" to={REPORT}>Read the full report</RouterLink></p>
            </div>
            <figure className="real-fig" data-component="Public report: who the assistants name">
              <figcaption>Answers that name each brand, of 40</figcaption>
              <ul className="bars">
                {REAL.map(([name, n]) => (
                  <li key={name} className={name === 'usersnap.com' ? 'you' : undefined}><span>{name}</span><span className="meter" aria-hidden="true"><i style={{ width: `${(n / REAL[0][1]) * 100}%` }}></i></span><b>{n}</b></li>
                ))}
              </ul>
            </figure>
          </div>
        </div>
      </section>


      <section className="how" id="how" aria-labelledby="how-h">
        <div className="wrap">
          <div className="head row">
            <div><p className="kicker">How it works</p>
            <h2 id="how-h">Your website in. Every AI answer out, in a minute.</h2></div>
            <p className="sub">No setup, no prompts to write. We do the asking.</p>
          </div>
          <ol className="flow stage st-wash">
            <li>
              <div className="piece" data-component="Queries: your buyers' questions">
                <p className="big">10<small>questions</small></p>
                <ul className="qs"><li><span>heronboard vs ridgevote</span><em className="tag win">you win this</em></li><li><span>best feedback board tool for a small saas</span><em className="tag win">you win this</em></li><li><span>public roadmap tools with a changelog</span><em className="tag lose">you lose this</em></li></ul>
              </div>
              <h3><span className="ord">First</span>We write your buyers’ questions</h3>
              <p>From your homepage and up to ten more pages, in the words a buyer types.</p>
            </li>
            <li>
              <div className="piece" data-component="Overview: one row per engine">
                <p className="big">50<small>answers read</small></p>
                <ul className="marks" aria-label="Five assistants">
                  <li><svg aria-hidden="true"><use href="#b-chatgpt"/></svg><span className="sr">ChatGPT</span></li>
                  <li><svg aria-hidden="true"><use href="#b-gemini"/></svg><span className="sr">Gemini</span></li>
                  <li><svg aria-hidden="true"><use href="#b-perplexity"/></svg><span className="sr">Perplexity</span></li>
                  <li><svg aria-hidden="true"><use href="#b-claude"/></svg><span className="sr">Claude</span></li>
                  <li><svg aria-hidden="true"><use href="#b-google"/></svg><span className="sr">Google AI Overviews</span></li>
                </ul>
              </div>
              <h3><span className="ord">Then</span>Five assistants answer each one</h3>
              <p>Every question goes to every assistant, and we read each answer for you.</p>
            </li>
            <li>
              <div className="piece" data-component="Overview: score">
                <p className="big">66<small>/100</small></p>
                <p><em className="tag amber">Sometimes named</em></p>
                <dl className="trio"><div><dt>Recommended</dt><dd>14</dd></div><div><dt>Named</dt><dd>22</dd></div><div><dt>Cited</dt><dd>12</dd></div></dl>
              </div>
              <h3><span className="ord">Next</span>You get one score</h3>
              <p>Out of 100, with recommended, named and cited counted apart.</p>
            </li>
            <li>
              <div className="piece" data-component="Fixes: top fix">
                <p className="big you">+14<small>pts</small></p>
                <ul className="gains"><li className="on"><b>+14</b><span className="meter" aria-hidden="true"><i style={{ width: '100%' }}></i></span></li><li><b>+9</b><span className="meter" aria-hidden="true"><i style={{ width: '64%' }}></i></span></li><li><b>+4</b><span className="meter" aria-hidden="true"><i style={{ width: '29%' }}></i></span></li></ul>
                <p className="fx">Get listed on G2 and the r/SaaS threads</p>
              </div>
              <h3><span className="ord">Last</span>And the fix, written for you</h3>
              <p>Ranked by what it adds. One click drafts it; you paste it.</p>
            </li>
          </ol>
        </div>
      </section>


      <section className="answers" id="answers" aria-labelledby="answers-h">
        <div className="wrap">
          <div className="head l">
            <p className="kicker">The answers</p>
            <h2 id="answers-h">See the exact answer, with your name in it.</h2>
            <p className="sub">Are you in it, how high, and which sites it read. Every answer, every assistant.</p>
          </div>
          <div className="bento">
            <div className="cell c-answer st-you">
              <p className="cell-k">Are you in it?</p>
              <article className="chat" data-component="Answer viewer: the answer with your name marked" aria-label="ChatGPT's answer to best feedback board tool for a small saas">
                <header><svg aria-hidden="true"><use href="#b-chatgpt"/></svg>ChatGPT</header>
                <p className="ask">best feedback board tool for a small saas</p>
                <ol className="reply">
                  <li><span className="nm">Ridgevote</span></li>
                  <li><span className="nm you">Heronboard</span>, feedback boards, a public roadmap and a changelog</li>
                  <li><span className="nm">Ferrylog</span></li>
                </ol>
                <p className="srcs"><span>g2.com</span><span>reddit.com</span><span className="you">heronboard.com/boards</span></p>
              </article>
              <p className="pin"><em className="tag win">Named</em></p>
              <p className="cell-foot"><b>22 of 50</b> answers named you this run.</p>
            </div>
            <div className="cell c-rank st-ink" data-component="Where you win: position in the answer">
              <p className="cell-k">How high?</p>
              <p className="huge">#2</p>
              <p className="cell-s">Second of three, after Ridgevote.</p>
            </div>
            <div className="cell c-src st-amber" data-component="Sources: pages the engines cited">
              <p className="cell-k">Which sites did it read?</p>
              <ul className="bars">
                <li><span>g2.com</span><span className="meter" aria-hidden="true"><i style={{ width: '100%' }}></i></span><b>9</b></li>
                <li><span>reddit.com</span><span className="meter" aria-hidden="true"><i style={{ width: '66.7%' }}></i></span><b>6</b></li>
                <li><span>producthunt.com</span><span className="meter" aria-hidden="true"><i style={{ width: '55.6%' }}></i></span><b>5</b></li>
                <li className="you"><span>heronboard.com</span><span className="meter" aria-hidden="true"><i style={{ width: '33.3%' }}></i></span><b>3</b></li>
              </ul>
            </div>
          </div>
        </div>
      </section>


      <section className="fixes" id="fixes" aria-labelledby="fixes-h">
        <div className="wrap">
          <div className="stage st-amber fx-stage">
            <div className="fx-head">
              <div><p className="kicker">One-click fixes</p>
              <h2 id="fixes-h">One click writes the fix. You paste it.</h2></div>
              <p className="sub">Every fix is ranked by the points it adds. Press its button and the work is written from your own site’s facts.</p>
            </div>
            <div className="acts">
              <article className="act" data-component="Fix card: draft outreach">
                <p className="act-top"><b className="act-gain">+14<small>pts</small></b><span className="act-kind">Earn a mention</span></p>
                <h3>Get listed on G2 and the r/SaaS threads</h3>
                <p className="act-btn"><span className="b-ink">Draft outreach</span></p>
                <div className="act-out">
                  <p className="act-l">The message, written</p>
                  <p>Your roundup of feature-voting tools lists Ridgevote and Ferrylog. Heronboard does the same job, with a public roadmap and a changelog.</p>
                </div>
                <p className="act-copy">Copy message</p>
              </article>
              <article className="act" data-component="Fix card: ready to paste">
                <p className="act-top"><b className="act-gain">+9<small>pts</small></b><span className="act-kind">Create a page</span></p>
                <h3>Publish a feature-voting FAQ page</h3>
                <p className="act-btn"><span className="b-ink">Ready to paste</span></p>
                <div className="act-out">
                  <p className="act-l">The page, written</p>
                  <p>Can customers vote without creating an account?</p>
                  <p>How do you keep a public board free of spam?</p>
                </div>
                <p className="act-copy">Copy page</p>
              </article>
              <article className="act" data-component="Fix card: rewrite this page">
                <p className="act-top"><b className="act-gain is-word">Any page</b><span className="act-kind">Refresh a page</span></p>
                <h3>Rewrite heronboard.com/boards</h3>
                <p className="act-btn"><span className="b-ink">Rewrite this page</span></p>
                <div className="act-out">
                  <p className="act-l">Your page, in the blocks AI quotes</p>
                  <p>A passage an assistant can quote</p>
                  <p>An FAQ, with its markup</p>
                  <p>A comparison table</p>
                </div>
                <p className="act-copy">Copy all as Markdown</p>
              </article>
            </div>
            <p className="fx-foot">Nothing is published or sent for you. Mark a fix done, and next Monday’s run shows what moved.</p>
            <p className="cta-row mid-cta"><a className="btn btn-ink" href="#pricing">See plans, from {amount(INDIE.price)} a month</a></p>
          </div>
        </div>
      </section>


      <section className="score" id="score" aria-labelledby="score-h">
        <div className="wrap">
          <div className="head c">
            <p className="kicker">Your score</p>
            <h2 id="score-h">One score out of 100, built from four checks.</h2>
            <p className="sub">So you can see which part is holding the number down.</p>
          </div>
          <div className="sc-card" data-component="Overview: score breakdown">
            <div className="sc-total"><p className="sc-big">66<small>/100</small></p><p><em className="tag amber">Sometimes named</em></p><p className="sc-sum">22 + 18 + 15 + 11 = 66</p></div>
            <ol className="sc-parts">
              <li><p className="sc-n">22<small>of 50</small></p><span className="meter" aria-hidden="true"><i style={{ width: '44%' }}></i></span><h3>Answers you’re in</h3><p>An assistant names you or links your site.</p></li>
              <li><p className="sc-n">18<small>of 20</small></p><span className="meter" aria-hidden="true"><i style={{ width: '90%' }}></i></span><h3>Listed near the top</h3><p>First counts in full, second and third count less.</p></li>
              <li><p className="sc-n">15<small>of 15</small></p><span className="meter" aria-hidden="true"><i style={{ width: '100%' }}></i></span><h3>Described like your site</h3><p>What they say about you matches your own pages.</p></li>
              <li><p className="sc-n">11<small>of 15</small></p><span className="meter" aria-hidden="true"><i style={{ width: '73%' }}></i></span><h3>Easy for AI to read</h3><p>Robots.txt, text that shows without JavaScript, an About page.</p></li>
            </ol>
          </div>
        </div>
      </section>


      <section className="rivals" id="rivals" aria-labelledby="rivals-h">
        <div className="wrap">
          <div className="riv-head">
            <div><p className="kicker">Your rivals</p>
            <h2 id="rivals-h">Know which rival took your place.</h2>
            <p className="sub">Share of the answers over ten runs. Ridgevote still leads; you are closing.</p></div>
            <dl className="duel">
              <div><dt><span className="sw" style={{ '--c': '#e0857a' } as CSSProperties}></span>Ridgevote</dt><dd>29%</dd></div>
              <div className="you"><dt><span className="sw" style={{ '--c': '#5baeca' } as CSSProperties}></span>heronboard.com</dt><dd>23%</dd></div>
            </dl>
          </div>
          <figure className="sov" data-component="Competitors: share of voice over time">
            <svg viewBox="0 0 1376 360" role="img" aria-label="Share of voice over ten runs, Jul 13 to Sep 14: Ridgevote falls from about 40% to 29%; heronboard.com rises from about 11% to 23%; Ferrylog 15%, Plankboard 9%, Votewell 4%, Roadloop 2%.">
              <g className="grid-l"><line x1="24" x2="1176" y1="10" y2="10"/><line x1="24" x2="1176" y1="90" y2="90"/><line x1="24" x2="1176" y1="170" y2="170"/><line x1="24" x2="1176" y1="250" y2="250"/><line x1="24" x2="1176" y1="330" y2="330"/></g>
              <g className="ax"><text x="0" y="14">40</text><text x="0" y="94">30</text><text x="0" y="174">20</text><text x="0" y="254">10</text></g>
              <path className="area" d="M24.0 242.0 C45.3 240.7 109.3 238.0 152.0 234.0 C194.7 230.0 237.3 222.0 280.0 218.0 C322.7 214.0 365.3 214.0 408.0 210.0 C450.7 206.0 493.3 199.3 536.0 194.0 C578.7 188.7 621.3 179.3 664.0 178.0 C706.7 176.7 749.3 184.7 792.0 186.0 C834.7 187.3 877.3 190.0 920.0 186.0 C962.7 182.0 1005.3 168.7 1048.0 162.0 C1090.7 155.3 1154.7 148.7 1176.0 146.0 L1176 330 L24 330Z"/>
              <g className="ln" fill="none" strokeWidth="2">
                <path stroke="#c58fd0" d="M24.0 298.0 C45.3 298.0 109.3 298.0 152.0 298.0 C194.7 298.0 237.3 296.7 280.0 298.0 C322.7 299.3 365.3 304.7 408.0 306.0 C450.7 307.3 493.3 307.3 536.0 306.0 C578.7 304.7 621.3 298.0 664.0 298.0 C706.7 298.0 749.3 303.3 792.0 306.0 C834.7 308.7 877.3 312.7 920.0 314.0 C962.7 315.3 1005.3 314.0 1048.0 314.0 C1090.7 314.0 1154.7 314.0 1176.0 314.0"/>
                <path stroke="#7aa6e0" d="M24.0 282.0 C45.3 282.0 109.3 282.0 152.0 282.0 C194.7 282.0 237.3 283.3 280.0 282.0 C322.7 280.7 365.3 275.3 408.0 274.0 C450.7 272.7 493.3 271.3 536.0 274.0 C578.7 276.7 621.3 288.7 664.0 290.0 C706.7 291.3 749.3 283.3 792.0 282.0 C834.7 280.7 877.3 280.7 920.0 282.0 C962.7 283.3 1005.3 287.3 1048.0 290.0 C1090.7 292.7 1154.7 296.7 1176.0 298.0"/>
                <path stroke="#8fc08a" d="M24.0 234.0 C45.3 234.0 109.3 234.0 152.0 234.0 C194.7 234.0 237.3 232.7 280.0 234.0 C322.7 235.3 365.3 240.7 408.0 242.0 C450.7 243.3 493.3 239.3 536.0 242.0 C578.7 244.7 621.3 256.7 664.0 258.0 C706.7 259.3 749.3 251.3 792.0 250.0 C834.7 248.7 877.3 248.7 920.0 250.0 C962.7 251.3 1005.3 256.7 1048.0 258.0 C1090.7 259.3 1154.7 258.0 1176.0 258.0"/>
                <path stroke="#d9b56a" d="M24.0 194.0 C45.3 194.0 109.3 192.7 152.0 194.0 C194.7 195.3 237.3 200.7 280.0 202.0 C322.7 203.3 365.3 200.7 408.0 202.0 C450.7 203.3 493.3 210.0 536.0 210.0 C578.7 210.0 621.3 204.7 664.0 202.0 C706.7 199.3 749.3 195.3 792.0 194.0 C834.7 192.7 877.3 192.7 920.0 194.0 C962.7 195.3 1005.3 199.3 1048.0 202.0 C1090.7 204.7 1154.7 208.7 1176.0 210.0"/>
                <path stroke="#e0857a" strokeWidth="3" d="M24.0 14.0 C45.3 15.3 109.3 20.7 152.0 22.0 C194.7 23.3 237.3 18.7 280.0 22.0 C322.7 25.3 365.3 37.3 408.0 42.0 C450.7 46.7 493.3 46.0 536.0 50.0 C578.7 54.0 621.3 60.7 664.0 66.0 C706.7 71.3 749.3 78.0 792.0 82.0 C834.7 86.0 877.3 88.7 920.0 90.0 C962.7 91.3 1005.3 88.7 1048.0 90.0 C1090.7 91.3 1154.7 96.7 1176.0 98.0"/>
                <path stroke="#5baeca" strokeWidth="4" d="M24.0 242.0 C45.3 240.7 109.3 238.0 152.0 234.0 C194.7 230.0 237.3 222.0 280.0 218.0 C322.7 214.0 365.3 214.0 408.0 210.0 C450.7 206.0 493.3 199.3 536.0 194.0 C578.7 188.7 621.3 179.3 664.0 178.0 C706.7 176.7 749.3 184.7 792.0 186.0 C834.7 187.3 877.3 190.0 920.0 186.0 C962.7 182.0 1005.3 168.7 1048.0 162.0 C1090.7 155.3 1154.7 148.7 1176.0 146.0"/>
              </g>
              <g className="ends">
                <circle cx="1176" cy="98" r="5" fill="#e0857a"/><text x="1192" y="104" fill="#e0857a">Ridgevote 29%</text>
                <circle cx="1176" cy="146" r="6" fill="#5baeca"/><text x="1192" y="152" fill="#5baeca" className="you">heronboard.com 23%</text>
                <circle cx="1176" cy="210" r="4" fill="#d9b56a"/><text x="1192" y="216" fill="#d9b56a">Ferrylog 15%</text>
                <circle cx="1176" cy="258" r="4" fill="#8fc08a"/><text x="1192" y="264" fill="#8fc08a">Plankboard 9%</text>
                <circle cx="1176" cy="298" r="4" fill="#7aa6e0"/><text x="1192" y="294" fill="#7aa6e0">Votewell 4%</text>
                <circle cx="1176" cy="314" r="4" fill="#c58fd0"/><text x="1192" y="322" fill="#c58fd0">Roadloop 2%</text>
              </g>
              <g className="ax x"><text x="24" y="356">Jul 13</text><text x="280" y="356">Jul 27</text><text x="536" y="356">Aug 10</text><text x="792" y="356">Aug 24</text><text x="1048" y="356">Sep 7</text><text x="1176" y="356" textAnchor="end">Sep 14</text></g>
            </svg>
          </figure>
        </div>
      </section>


      <section className="plan" id="plan" aria-labelledby="plan-h">
        <div className="wrap">
          <div className="head row">
            <div><p className="kicker">Weekly tracking</p>
            <h2 id="plan-h">See what moved, every Monday.</h2></div>
            <p className="sub">We ask again each week and show what moved after each fix.</p>
          </div>
          <div className="stage st-sand climb" data-component="Overview: score over time">
            <div className="climb-n"><p><span>Jul 13</span><b>41</b></p><p className="you"><span>Sep 14</span><b>66</b></p></div>
            <svg viewBox="0 0 1376 320" role="img" aria-label="Score over ten weekly runs: 41, 44, 43, 48, 52, 51, 55, 58, 61, 66.">
              <g className="grid-l"><line x1="40" x2="1336" y1="0" y2="0"/><line x1="40" x2="1336" y1="75" y2="75"/><line x1="40" x2="1336" y1="150" y2="150"/><line x1="40" x2="1336" y1="225" y2="225"/></g>
              <g className="ax"><text x="12" y="-5">70</text><text x="12" y="70">60</text><text x="12" y="145">50</text><text x="12" y="220">40</text></g>
              <path className="score" pathLength="1" d="M40.0 217.5 C64.0 213.8 136.0 197.5 184.0 195.0 C232.0 192.5 280.0 207.5 328.0 202.5 C376.0 197.5 424.0 176.2 472.0 165.0 C520.0 153.8 568.0 138.8 616.0 135.0 C664.0 131.2 712.0 146.2 760.0 142.5 C808.0 138.8 856.0 121.2 904.0 112.5 C952.0 103.8 1000.0 97.5 1048.0 90.0 C1096.0 82.5 1144.0 77.5 1192.0 67.5 C1240.0 57.5 1312.0 36.2 1336.0 30.0"/>
              <g className="dots"><circle cx="40" cy="217.5" r="6"/><circle cx="184" cy="195" r="4"/><circle cx="328" cy="202.5" r="4"/><circle cx="472" cy="165" r="4"/><circle cx="616" cy="135" r="4"/><circle cx="760" cy="142.5" r="4"/><circle cx="904" cy="112.5" r="4"/><circle cx="1048" cy="90" r="4"/><circle cx="1192" cy="67.5" r="4"/><circle className="last" cx="1336" cy="30" r="8"/></g>
              <g className="ax x"><text x="40" y="312">Jul 13</text><text x="328" y="312">Jul 27</text><text x="616" y="312">Aug 10</text><text x="904" y="312">Aug 24</text><text x="1192" y="312">Sep 7</text><text x="1336" y="312" textAnchor="end">Sep 14</text></g>
            </svg>
            <p className="flag f-last"><b>+5</b> this Monday</p>
            <p className="flag f-mid"><b>+4</b> Aug 10</p>
            <dl className="week">
              <div><dt>Monday</dt><dd><b>We ask again.</b> Every assistant, your questions.</dd></div>
              <div><dt>Monday</dt><dd><b>One email.</b> Your new score and what moved.<span className="subj">Heronboard: 66 this week, up 5</span></dd></div>
              <div><dt>Any day</dt><dd><b>Mark a fix done.</b> We watch its questions.</dd></div>
            </dl>
          </div>
          <ul className="also" aria-label="Also in every plan">
            <li><h3>What AI gets wrong about you</h3><p>Each claim an assistant makes, checked against your site, with the correction.</p></li>
            <li><h3>Whether AI can read your site</h3><p>We visit as each AI crawler and report what it got.</p></li>
            <li><h3>Alerts worth opening</h3><p>An email when your score drops or a rival overtakes you, confirmed by two runs.</p></li>
            <li><h3>Your market</h3><p>Questions asked in your buyers’ country and language.</p></li>
          </ul>
          <p className="cta-row mid-cta"><a className="btn btn-ink" href="#pricing">See plans, from {amount(INDIE.price)} a month</a></p>
        </div>
      </section>


      <section className="compare" id="compare" aria-labelledby="compare-h">
        <div className="wrap">
          <div className="head row">
            <div><p className="kicker">Compare tools</p>
            <h2 id="compare-h">How we differ from Otterly, Peec, Profound and AthenaHQ</h2></div>
            <p className="sub">They track more prompts than we do and give you charts to read. We track {COMPANY.queries} questions and write the fix for each one you lose. If you have an SEO team that wants raw data, pick one of them.</p>
          </div>
          <div className="cmp-card" data-component="Comparison table">
            <table className="cmp">
              <thead><tr><th scope="col">Tool</th><th scope="col">Entry price</th><th scope="col">What it buys</th><th scope="col">Assistants</th><th scope="col">What comes back</th></tr></thead>
              <tbody>
                <tr className="us"><th scope="row"><span className="ct"><img src="/landing/logos/whoaiknows.png" width={40} height={40} alt="" loading="lazy" />Who AI Knows</span></th><td data-l="Entry price"><b>{amount(COMPANY.price)} / mo</b><small>Company plan. Plans start at {amount(INDIE.price)}.</small></td><td data-l="What it buys">{COMPANY.queries} questions, {COMPANY.rivals} rivals, weekly run</td><td data-l="Assistants"><span className="ce"><svg aria-hidden="true"><use href="#b-chatgpt"/></svg><svg aria-hidden="true"><use href="#b-gemini"/></svg><svg aria-hidden="true"><use href="#b-perplexity"/></svg><svg aria-hidden="true"><use href="#b-claude"/></svg><svg aria-hidden="true"><use href="#b-google"/></svg></span><span>All five, included</span></td><td data-l="What comes back"><span className="cb">Ranked fixes, each drafted in one click</span></td></tr>
                <tr><th scope="row"><span className="ct"><img src="/landing/logos/otterly.png" width={40} height={40} alt="" loading="lazy" />Otterly</span></th><td data-l="Entry price">{RIVAL_PRICE.otterly}</td><td data-l="What it buys">15 prompts at entry</td><td data-l="Assistants">Four; more are paid add-ons</td><td data-l="What comes back">Monitoring, weekly recommendations</td></tr>
                <tr><th scope="row"><span className="ct"><img src="/landing/logos/peec.png" width={40} height={40} alt="" loading="lazy" />Peec AI</span></th><td data-l="Entry price">{RIVAL_PRICE.peec}</td><td data-l="What it buys">50 prompts</td><td data-l="Assistants">Pick three; Claude on Enterprise</td><td data-l="What comes back">Monitoring dashboard</td></tr>
                <tr><th scope="row"><span className="ct"><img src="/landing/logos/profound.png" width={40} height={40} alt="" loading="lazy" />Profound</span></th><td data-l="Entry price">{RIVAL_PRICE.profound}</td><td data-l="What it buys">50 prompts</td><td data-l="Assistants">Limited at entry</td><td data-l="What comes back">Dashboard; content agents on higher plans</td></tr>
                <tr><th scope="row"><span className="ct"><img src="/landing/logos/athenahq.png" width={40} height={40} alt="" loading="lazy" />AthenaHQ</span></th><td data-l="Entry price">{RIVAL_PRICE.athenahq}</td><td data-l="What it buys">3,600 credits, one per answer</td><td data-l="Assistants">Nine or more models</td><td data-l="What comes back">Dashboard; actions on Enterprise</td></tr>
              </tbody>
            </table>
          </div>
          <p className="cmp-note">Competitor figures from published pricing comparisons, Oct to Nov 2026.</p>
        </div>
      </section>


      <section className="fit" id="fit" aria-labelledby="fit-h">
        <div className="wrap">
          <div className="head row">
            <div><p className="kicker">Before you pay</p>
            <h2 id="fit-h">Built for a short list of questions, and a team that can act on them.</h2></div>
          </div>
          <div className="fit-grid">
            <div className="fit-yes" data-component="Fit: for you if">
              <h3>For you if</h3>
              <ul><li>5 to 50 person software or services companies</li><li>You already pay to be found: ads, SEO or content</li><li>Someone on the team can edit the website</li><li>You care about 10 to 50 buying questions</li></ul>
            </div>
            <div className="fit-no" data-component="Fit: not for you if">
              <h3>Not for you if</h3>
              <ul><li>You need a thousand keywords tracked daily</li><li>You want seats, roles and team workspaces</li><li>Nobody can change the site</li><li>You want charts to explore more than a to-do list</li></ul>
            </div>
          </div>
        </div>
      </section>


      <section className="pricing" id="pricing" aria-labelledby="pricing-h">
        <div className="wrap">
          <div className="head c">
            <p className="kicker">Pricing</p>
            <h2 id="pricing-h">Plans start at {INDIE.price}. Cancel any time.</h2>
            <p className="sub">Every plan asks all five assistants every Monday, for one website.</p>
          </div>
          <div className="plans">
            {PLANS.map((p) => {
              const upTo = p.key === 'company' ? 'Up to ' : ''
              return (
                <article key={p.key} className={`plan-card${p.key === PICK ? ' is-pick' : ''}`}>
                  <h3>{p.name}</h3>
                  <p className="price"><b>{amount(p.price)}</b> {period(p)}</p>
                  <p className="for">{FOR[p.key]}{p.yearPrice ? ` Or ${p.yearPrice}, by email.` : ''}</p>
                  <dl>
                    <div><dt>Buyer questions</dt><dd>{upTo}{p.queries}</dd></div>
                    <div><dt>Rivals</dt><dd>Up to {p.rivals}, you choose</dd></div>
                    <div><dt>AI assistants</dt><dd>{allEngines}</dd></div>
                    <div><dt>Answers a week</dt><dd>{upTo}{p.queries * ENGINE_COUNT}, with sources</dd></div>
              <div><dt>Page rewrites a week</dt><dd>{p.rewrites}</dd></div>
              <div><dt>Outreach drafts a week</dt><dd>{p.outreach}</dd></div>
                  </dl>
                  <RouterLink className={`btn btn-${p.key === PICK ? 'paper' : 'line'}`} to={planHref(p.key)} onClick={() => rememberPlan(p.key)}>Start at {amount(p.price)}</RouterLink>
                </article>
              )
            })}
          </div>
        </div>
      </section>


      <section className="faq" id="questions" aria-labelledby="faq-h">
        <div className="wrap grid">
          <div className="head l span-5">
            <p className="kicker">FAQ</p>
            <h2 id="faq-h">Before you pick a plan, the short answers.</h2>
            <p className="sub">Or <RouterLink to={REPORT}>see a real report</RouterLink> first.</p>
          </div>
          <div className="faq-list span-7">
            <details open><summary>What do I need to start?</summary><p>Your website, an email address and a plan. The first run takes about a minute.</p></details>
            <details><summary>Why not type the question into ChatGPT myself?</summary><p>You would get one answer, from one assistant, at one moment; ask again tomorrow and the wording changes. We ask all five assistants your ten buyer questions and show you all fifty answers, so you see a measurement rather than one reading.</p></details>
            <details><summary>Are the points guaranteed?</summary><p>No, they are a forecast from your answers and site. Assistants word their answers a little differently each time they are asked, so two ratings of one site on the same day can differ by about 4 points.</p></details>
            <details><summary>What is the difference between recommended, named and cited?</summary><p>Recommended means an assistant names you before anyone else. Named means it writes your business into its answer. Cited means it links your site as a source. The score counts named or cited.</p></details>
            <details><summary>What does “described like your site” mean?</summary><p>Whether what an assistant says about you matches your own site. A description that gets everything right counts in full, one with a wrong fact counts half, and a wrong one counts nothing. You see the claim beside your site’s own line.</p></details>
            <details><summary>What does {amount(COMPANY.price)} buy, and what does it not?</summary><p>One website, up to {COMPANY.queries} buyer questions and {COMPANY.rivals} rivals, asked on all five assistants every Monday, with the pages assistants cite read for you and every answer exported as a spreadsheet. It does not cover a second website, extra seats, or runs every day.</p></details>
            <details><summary>What does one click do?</summary><p>On a fix, one button drafts the work: a rewrite of your page in the blocks assistants quote, an outreach message to a site that cites your rivals, or text that is ready to paste. Each plan has a weekly number of drafts.</p></details>
            <details><summary>Do you change my site for me?</summary><p>No. We write the page, the passage or the message, and you or whoever built your site publishes it. Nothing is published or sent for you.</p></details>
            <details><summary>Can I cancel a plan?</summary><p>Yes, on your billing page, which our payment provider runs. It also shows when your paid period ends.</p></details>
            <details><summary>Who’s behind this?</summary><p>An independent product of Nolabs Tech Private Limited, built by a small team. Who runs it and how a rating is made are on the <RouterLink to="/about">about page</RouterLink>.</p></details>
          </div>
        </div>
      </section>


      <section className="closing" id="closing" aria-labelledby="closing-h">
        <div className="wrap">
          <div className="close-stage">
            <h2 id="closing-h">Find out what AI says about <em>your business</em>.</h2>
            <p className="cta-row"><a className="btn btn-paper" href="#pricing">See plans, from {amount(INDIE.price)} a month</a><RouterLink className="btn btn-ghost" to={REPORT}>See a real report</RouterLink></p>
            <ul className="assure">
              <li>All five assistants</li>
              <li>Asked again every Monday</li>
              <li>Cancel any time</li>
            </ul>
            <figure className="ticket" data-component="Overview: your first run">
              <figcaption>Your first report, on <b>yoursite.com</b></figcaption>
              <div className="tk">
                <div className="tk-score"><p className="tk-l">Your score</p><p className="tk-big"><span>?</span><small>/100</small></p><p className="tk-s">Recommended, named and cited.</p></div>
                <div className="tk-ask"><p className="tk-l">Five assistants answer your buyers’ questions</p><ul><li><span className="lg"><svg aria-hidden="true"><use href="#b-chatgpt"/></svg></span><b>ChatGPT</b><em>names you?</em></li><li><span className="lg"><svg aria-hidden="true"><use href="#b-gemini"/></svg></span><b>Gemini</b><em>names you?</em></li><li><span className="lg"><svg aria-hidden="true"><use href="#b-perplexity"/></svg></span><b>Perplexity</b><em>names you?</em></li><li><span className="lg"><svg aria-hidden="true"><use href="#b-claude"/></svg></span><b>Claude</b><em>names you?</em></li><li><span className="lg"><svg aria-hidden="true"><use href="#b-google"/></svg></span><b>Google AI Overviews</b><em>names you?</em></li></ul><p className="tk-s">Every answer, word for word.</p></div>
                <div className="tk-rival"><p className="tk-l">Who is named instead</p><p className="tk-mono" aria-hidden="true"><i>?</i><i>?</i><i>?</i></p><p className="tk-s">The rivals taking your answers.</p></div>
                <div className="tk-fix"><p className="tk-l">The fix worth the most</p><p className="tk-big you"><span>+?</span><small>pts</small></p><p className="tk-s">Ranked by points.</p></div>
              </div>
            </figure>
          </div>
        </div>
      </section>

      </main>

      <SiteFooter onLanding />
    </div>
  )
}
