import { useEffect, useRef, useState, type CSSProperties, type FormEvent, type ReactNode } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { ApiError, createRating } from '../api'
import { COUNTRIES, LANGUAGES } from '../markets'
import { op } from '../analytics'
import { PLANS, PICK, amount, period, rememberPlan } from '../plan'
import { allEngines, engineLabel } from '../api'
import { useSession } from '../session'
import { SiteFooter, SiteHeader } from '../components/PublicChrome'
import '@fontsource/ibm-plex-mono/latin-400.css'
import './fonts.css'
import './landing.css'

// The v7 landing, ported from atelier-workspace/whoaiknows/v7/site/index.html.
// The markup structure and every class name are the design's; the page's inline
// scripts are the React below. The design brings its own header and footer, so
// PublicShell in App.tsx renders neither on this route — and the landing is the
// page's only <main>, exactly as the static page is.

// The symbol sheet: brand marks (svgl / simple-icons) and the result marks the
// answer rows point at. Raw markup — it is aria-hidden and static, and a
// hundred gradient stops hand-converted to JSX buy nothing.
const SPRITE = `<symbol id="m-named" viewBox="0 0 14 14"><circle cx="7" cy="7" r="6" fill="currentColor"/></symbol>
  <symbol id="m-linked" viewBox="0 0 14 14"><circle cx="7" cy="7" r="5.4" fill="none" stroke="currentColor" stroke-width="1.2"/><path d="M7 1.6a5.4 5.4 0 0 0 0 10.8z" fill="currentColor"/></symbol>
  <symbol id="m-none" viewBox="0 0 14 14"><circle cx="7" cy="7" r="5.4" fill="none" stroke="currentColor" stroke-width="1.2"/></symbol>
  <!-- brand marks, icon size only: svgl.app (ChatGPT = OpenAI, Gemini, Claude, Google, Reddit) via first.sh logo; simple-icons via icon.sh (Perplexity, G2: no svgl G2; the svgl Perplexity stroke mark is 0.3px at 16px). Brand colours for these marks only. -->
  <symbol id="b-chatgpt" viewBox="0 0 256 260"><path d="M239.184 106.203a64.716 64.716 0 0 0-5.576-53.103C219.452 28.459 191 15.784 163.213 21.74A65.586 65.586 0 0 0 52.096 45.22a64.716 64.716 0 0 0-43.23 31.36c-14.31 24.602-11.061 55.634 8.033 76.74a64.665 64.665 0 0 0 5.525 53.102c14.174 24.65 42.644 37.324 70.446 31.36a64.72 64.72 0 0 0 48.754 21.744c28.481.025 53.714-18.361 62.414-45.481a64.767 64.767 0 0 0 43.229-31.36c14.137-24.558 10.875-55.423-8.083-76.483Zm-97.56 136.338a48.397 48.397 0 0 1-31.105-11.255l1.535-.87 51.67-29.825a8.595 8.595 0 0 0 4.247-7.367v-72.85l21.845 12.636c.218.111.37.32.409.563v60.367c-.056 26.818-21.783 48.545-48.601 48.601Zm-104.466-44.61a48.345 48.345 0 0 1-5.781-32.589l1.534.921 51.722 29.826a8.339 8.339 0 0 0 8.441 0l63.181-36.425v25.221a.87.87 0 0 1-.358.665l-52.335 30.184c-23.257 13.398-52.97 5.431-66.404-17.803ZM23.549 85.38a48.499 48.499 0 0 1 25.58-21.333v61.39a8.288 8.288 0 0 0 4.195 7.316l62.874 36.272-21.845 12.636a.819.819 0 0 1-.767 0L41.353 151.53c-23.211-13.454-31.171-43.144-17.804-66.405v.256Zm179.466 41.695-63.08-36.63L161.73 77.86a.819.819 0 0 1 .768 0l52.233 30.184a48.6 48.6 0 0 1-7.316 87.635v-61.391a8.544 8.544 0 0 0-4.4-7.213Zm21.742-32.69-1.535-.922-51.619-30.081a8.39 8.39 0 0 0-8.492 0L99.98 99.808V74.587a.716.716 0 0 1 .307-.665l52.233-30.133a48.652 48.652 0 0 1 72.236 50.391v.205ZM88.061 139.097l-21.845-12.585a.87.87 0 0 1-.41-.614V65.685a48.652 48.652 0 0 1 79.757-37.346l-1.535.87-51.67 29.825a8.595 8.595 0 0 0-4.246 7.367l-.051 72.697Zm11.868-25.58 28.138-16.217 28.188 16.218v32.434l-28.086 16.218-28.188-16.218-.052-32.434Z"/></symbol>
  <symbol id="b-gemini" viewBox="0 0 296 298"><mask id="gemini-a" width="296" height="298" x="0" y="0" maskUnits="userSpaceOnUse" style="mask-type:alpha"><path fill="#3186FF" d="M141.201 4.886c2.282-6.17 11.042-6.071 13.184.148l5.985 17.37a184.004 184.004 0 0 0 111.257 113.049l19.304 6.997c6.143 2.227 6.156 10.91.02 13.155l-19.35 7.082a184.001 184.001 0 0 0-109.495 109.385l-7.573 20.629c-2.241 6.105-10.869 6.121-13.133.025l-7.908-21.296a184 184 0 0 0-109.02-108.658l-19.698-7.239c-6.102-2.243-6.118-10.867-.025-13.132l20.083-7.467A183.998 183.998 0 0 0 133.291 26.28l7.91-21.394Z"/></mask><g mask="url(#gemini-a)"><g filter="url(#gemini-b)"><ellipse cx="163" cy="149" fill="#3689FF" rx="196" ry="159"/></g><g filter="url(#gemini-c)"><ellipse cx="33.5" cy="142.5" fill="#F6C013" rx="68.5" ry="72.5"/></g><g filter="url(#gemini-d)"><ellipse cx="19.5" cy="148.5" fill="#F6C013" rx="68.5" ry="72.5"/></g><g filter="url(#gemini-e)"><path fill="#FA4340" d="M194 10.5C172 82.5 65.5 134.333 22.5 135L144-66l50 76.5Z"/></g><g filter="url(#gemini-f)"><path fill="#FA4340" d="M190.5-12.5C168.5 59.5 62 111.333 19 112L140.5-89l50 76.5Z"/></g><g filter="url(#gemini-g)"><path fill="#14BB69" d="M194.5 279.5C172.5 207.5 66 155.667 23 155l121.5 201 50-76.5Z"/></g><g filter="url(#gemini-h)"><path fill="#14BB69" d="M196.5 320.5C174.5 248.5 68 196.667 25 196l121.5 201 50-76.5Z"/></g></g><defs><filter id="gemini-b" width="464" height="390" x="-69" y="-46" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="18"/></filter><filter id="gemini-c" width="265" height="273" x="-99" y="6" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-d" width="265" height="273" x="-113" y="12" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-e" width="299.5" height="329" x="-41.5" y="-130" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-f" width="299.5" height="329" x="-45" y="-153" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-g" width="299.5" height="329" x="-41" y="91" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter><filter id="gemini-h" width="299.5" height="329" x="-39" y="132" color-interpolation-filters="sRGB" filterUnits="userSpaceOnUse"><feFlood flood-opacity="0" result="BackgroundImageFix"/><feBlend in="SourceGraphic" in2="BackgroundImageFix" result="shape"/><feGaussianBlur result="effect1_foregroundBlur_69_17998" stdDeviation="32"/></filter></defs></symbol>
  <symbol id="b-perplexity" viewBox="0 0 24 24"><path fill="#20808D" d="M22.398 7.09h-2.31V.068l-7.51 6.354V.158h-1.156v6.196L4.49 0v7.09H1.602v10.397H4.49V24l6.933-6.36v6.201h1.155v-6.047l6.932 6.181v-6.488h2.888zm-3.466-4.531v4.53h-5.355zm-13.286.067l4.869 4.464h-4.87zM2.758 16.332V8.245h7.847L4.49 14.36v1.972zm2.888 5.04v-6.534l5.776-5.776v7.011zm12.708.025l-5.776-5.15V9.061l5.776 5.776zm2.889-5.065H19.51V14.36l-6.115-6.115h7.848z"/></symbol>
  <symbol id="b-claude" viewBox="0 0 256 257"><path fill="#D97757" d="m50.228 170.321 50.357-28.257.843-2.463-.843-1.361h-2.462l-8.426-.518-28.775-.778-24.952-1.037-24.175-1.296-6.092-1.297L0 125.796l.583-3.759 5.12-3.434 7.324.648 16.202 1.101 24.304 1.685 17.629 1.037 26.118 2.722h4.148l.583-1.685-1.426-1.037-1.101-1.037-25.147-17.045-27.22-18.017-14.258-10.37-7.713-5.25-3.888-4.925-1.685-10.758 7-7.713 9.397.649 2.398.648 9.527 7.323 20.35 15.75L94.817 91.9l3.889 3.24 1.555-1.102.195-.777-1.75-2.917-14.453-26.118-15.425-26.572-6.87-11.018-1.814-6.61c-.648-2.723-1.102-4.991-1.102-7.778l7.972-10.823L71.42 0 82.05 1.426l4.472 3.888 6.61 15.101 10.694 23.786 16.591 32.34 4.861 9.592 2.592 8.879.973 2.722h1.685v-1.556l1.36-18.211 2.528-22.36 2.463-28.776.843-8.1 4.018-9.722 7.971-5.25 6.222 2.981 5.12 7.324-.713 4.73-3.046 19.768-5.962 30.98-3.889 20.739h2.268l2.593-2.593 10.499-13.934 17.628-22.036 7.778-8.749 9.073-9.657 5.833-4.601h11.018l8.1 12.055-3.628 12.443-11.342 14.388-9.398 12.184-13.48 18.147-8.426 14.518.778 1.166 2.01-.194 30.46-6.481 16.462-2.982 19.637-3.37 8.88 4.148.971 4.213-3.5 8.62-20.998 5.184-24.628 4.926-36.682 8.685-.454.324.519.648 16.526 1.555 7.065.389h17.304l32.21 2.398 8.426 5.574 5.055 6.805-.843 5.184-12.962 6.611-17.498-4.148-40.83-9.721-14-3.5h-1.944v1.167l11.666 11.406 21.387 19.314 26.767 24.887 1.36 6.157-3.434 4.86-3.63-.518-23.526-17.693-9.073-7.972-20.545-17.304h-1.36v1.814l4.73 6.935 25.017 37.59 1.296 11.536-1.814 3.76-6.481 2.268-7.13-1.297-14.647-20.544-15.1-23.138-12.185-20.739-1.49.843-7.194 77.448-3.37 3.953-7.778 2.981-6.48-4.925-3.436-7.972 3.435-15.749 4.148-20.544 3.37-16.333 3.046-20.285 1.815-6.74-.13-.454-1.49.194-15.295 20.999-23.267 31.433-18.406 19.702-4.407 1.75-7.648-3.954.713-7.064 4.277-6.286 25.47-32.405 15.36-20.092 9.917-11.6-.065-1.686h-.583L44.07 198.125l-12.055 1.555-5.185-4.86.648-7.972 2.463-2.593 20.35-13.999-.064.065Z"/></symbol>
  <symbol id="b-google" viewBox="0 0 268.152 273.883"><defs><linearGradient id="google-a"><stop offset="0" stop-color="#0fbc5c"/><stop offset="1" stop-color="#0cba65"/></linearGradient><linearGradient id="google-g"><stop offset=".231" stop-color="#0fbc5f"/><stop offset=".312" stop-color="#0fbc5f"/><stop offset=".366" stop-color="#0fbc5e"/><stop offset=".458" stop-color="#0fbc5d"/><stop offset=".54" stop-color="#12bc58"/><stop offset=".699" stop-color="#28bf3c"/><stop offset=".771" stop-color="#38c02b"/><stop offset=".861" stop-color="#52c218"/><stop offset=".915" stop-color="#67c30f"/><stop offset="1" stop-color="#86c504"/></linearGradient><linearGradient id="google-h"><stop offset=".142" stop-color="#1abd4d"/><stop offset=".248" stop-color="#6ec30d"/><stop offset=".312" stop-color="#8ac502"/><stop offset=".366" stop-color="#a2c600"/><stop offset=".446" stop-color="#c8c903"/><stop offset=".54" stop-color="#ebcb03"/><stop offset=".616" stop-color="#f7cd07"/><stop offset=".699" stop-color="#fdcd04"/><stop offset=".771" stop-color="#fdce05"/><stop offset=".861" stop-color="#ffce0a"/></linearGradient><linearGradient id="google-f"><stop offset=".316" stop-color="#ff4c3c"/><stop offset=".604" stop-color="#ff692c"/><stop offset=".727" stop-color="#ff7825"/><stop offset=".885" stop-color="#ff8d1b"/><stop offset="1" stop-color="#ff9f13"/></linearGradient><linearGradient id="google-b"><stop offset=".231" stop-color="#ff4541"/><stop offset=".312" stop-color="#ff4540"/><stop offset=".458" stop-color="#ff4640"/><stop offset=".54" stop-color="#ff473f"/><stop offset=".699" stop-color="#ff5138"/><stop offset=".771" stop-color="#ff5b33"/><stop offset=".861" stop-color="#ff6c29"/><stop offset="1" stop-color="#ff8c18"/></linearGradient><linearGradient id="google-d"><stop offset=".408" stop-color="#fb4e5a"/><stop offset="1" stop-color="#ff4540"/></linearGradient><linearGradient id="google-c"><stop offset=".132" stop-color="#0cba65"/><stop offset=".21" stop-color="#0bb86d"/><stop offset=".297" stop-color="#09b479"/><stop offset=".396" stop-color="#08ad93"/><stop offset=".477" stop-color="#0aa6a9"/><stop offset=".568" stop-color="#0d9cc6"/><stop offset=".667" stop-color="#1893dd"/><stop offset=".769" stop-color="#258bf1"/><stop offset=".859" stop-color="#3086ff"/></linearGradient><linearGradient id="google-e"><stop offset=".366" stop-color="#ff4e3a"/><stop offset=".458" stop-color="#ff8a1b"/><stop offset=".54" stop-color="#ffa312"/><stop offset=".616" stop-color="#ffb60c"/><stop offset=".771" stop-color="#ffcd0a"/><stop offset=".861" stop-color="#fecf0a"/><stop offset=".915" stop-color="#fecf08"/><stop offset="1" stop-color="#fdcd01"/></linearGradient><linearGradient xlink:href="#google-a" id="google-s" x1="219.7" x2="254.467" y1="329.535" y2="329.535" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-b" id="google-m" cx="109.627" cy="135.862" r="71.46" fx="109.627" fy="135.862" gradientTransform="matrix(-1.93688 1.043 1.45573 2.55542 290.525 -400.634)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-c" id="google-n" cx="45.259" cy="279.274" r="71.46" fx="45.259" fy="279.274" gradientTransform="matrix(-3.5126 -4.45809 -1.69255 1.26062 870.8 191.554)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-d" id="google-l" cx="304.017" cy="118.009" r="47.854" fx="304.017" fy="118.009" gradientTransform="matrix(2.06435 0 0 2.59204 -297.679 -151.747)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-e" id="google-o" cx="181.001" cy="177.201" r="71.46" fx="181.001" fy="177.201" gradientTransform="matrix(-.24858 2.08314 2.96249 .33417 -255.146 -331.164)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-f" id="google-p" cx="207.673" cy="108.097" r="41.102" fx="207.673" fy="108.097" gradientTransform="matrix(-1.2492 1.34326 -3.89684 -3.4257 880.501 194.905)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-g" id="google-r" cx="109.627" cy="135.862" r="71.46" fx="109.627" fy="135.862" gradientTransform="matrix(-1.93688 -1.043 1.45573 -2.55542 290.525 838.683)" gradientUnits="userSpaceOnUse"/><radialGradient xlink:href="#google-h" id="google-j" cx="154.87" cy="145.969" r="71.46" fx="154.87" fy="145.969" gradientTransform="matrix(-.0814 -1.93722 2.92674 -.11625 -215.135 632.86)" gradientUnits="userSpaceOnUse"/><filter id="google-q" width="1.097" height="1.116" x="-.048" y="-.058" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation="1.701"/></filter><filter id="google-k" width="1.033" height="1.02" x="-.017" y="-.01" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation=".242"/></filter><clipPath id="google-i" clipPathUnits="userSpaceOnUse"><path d="M371.378 193.24H237.083v53.438h77.167c-1.241 7.563-4.026 15.003-8.105 21.786-4.674 7.773-10.451 13.69-16.373 18.196-17.74 13.498-38.42 16.258-52.783 16.258-36.283 0-67.283-23.286-79.285-54.928-.484-1.149-.805-2.335-1.197-3.507a81.115 81.115 0 0 1-4.101-25.448c0-9.226 1.569-18.057 4.43-26.398 11.285-32.897 42.985-57.467 80.179-57.467 7.481 0 14.685.884 21.517 2.648a77.668 77.668 0 0 1 33.425 18.25l40.834-39.712c-24.839-22.616-57.219-36.32-95.844-36.32-30.878 0-59.386 9.553-82.748 25.7-18.945 13.093-34.483 30.625-44.97 50.985-9.753 18.879-15.094 39.8-15.094 62.294 0 22.495 5.35 43.633 15.103 62.337v.126c10.302 19.857 25.368 36.954 43.678 49.988 15.997 11.386 44.68 26.551 84.031 26.551 22.63 0 42.687-4.051 60.375-11.644 12.76-5.478 24.065-12.622 34.301-21.804 13.525-12.132 24.117-27.139 31.347-44.404 7.23-17.265 11.097-36.79 11.097-57.957 0-9.858-.998-19.87-2.689-28.968Z"/></clipPath></defs><g clip-path="url(#google-i)" transform="matrix(.95792 0 0 .98525 -90.174 -78.856)"><path fill="url(#google-j)" d="M92.076 219.958c.148 22.14 6.501 44.983 16.117 63.424v.127c6.949 13.392 16.445 23.97 27.26 34.452l65.327-23.67c-12.36-6.235-14.246-10.055-23.105-17.026-9.054-9.066-15.802-19.473-20.004-31.677h-.17l.17-.127c-2.765-8.058-3.037-16.613-3.14-25.503Z" filter="url(#google-k)"/><path fill="url(#google-l)" d="M237.083 79.025c-6.456 22.526-3.988 44.421 0 57.161 7.457.006 14.64.888 21.45 2.647a77.662 77.662 0 0 1 33.424 18.25l41.88-40.726c-24.81-22.59-54.667-37.297-96.754-37.332Z" filter="url(#google-k)"/><path fill="url(#google-m)" d="M236.943 78.847c-31.67 0-60.91 9.798-84.871 26.359a145.533 145.533 0 0 0-24.332 21.15c-1.904 17.744 14.257 39.551 46.262 39.37 15.528-17.936 38.495-29.542 64.056-29.542l.07.002-1.044-57.335c-.048 0-.093-.004-.14-.004Z" filter="url(#google-k)"/><path fill="url(#google-n)" d="m341.475 226.379-28.268 19.285c-1.24 7.562-4.028 15.002-8.107 21.786-4.674 7.772-10.45 13.69-16.373 18.196-17.702 13.47-38.328 16.244-52.687 16.255-14.842 25.102-17.444 37.675 1.043 57.934 22.877-.016 43.157-4.117 61.046-11.796 12.931-5.551 24.388-12.792 34.761-22.097 13.706-12.295 24.442-27.503 31.769-45 7.327-17.497 11.245-37.282 11.245-58.734Z" filter="url(#google-k)"/><path fill="#3086ff" d="M234.996 191.21v57.498h136.006c1.196-7.874 5.152-18.064 5.152-26.5 0-9.858-.996-21.899-2.687-30.998Z" filter="url(#google-k)"/><path fill="url(#google-o)" d="M128.39 124.327c-8.394 9.119-15.564 19.326-21.249 30.364-9.753 18.879-15.094 41.83-15.094 64.324 0 .317.026.627.029.944 4.32 8.224 59.666 6.649 62.456 0-.004-.31-.039-.613-.039-.924 0-9.226 1.57-16.026 4.43-24.367 3.53-10.289 9.056-19.763 16.123-27.926 1.602-2.031 5.875-6.397 7.121-9.016.475-.997-.862-1.557-.937-1.908-.083-.393-1.876-.077-2.277-.37-1.275-.929-3.8-1.414-5.334-1.845-3.277-.921-8.708-2.953-11.725-5.06-9.536-6.658-24.417-14.612-33.505-24.216Z" filter="url(#google-k)"/><path fill="url(#google-p)" d="M162.099 155.857c22.112 13.301 28.471-6.714 43.173-12.977l-25.574-52.664a144.74 144.74 0 0 0-26.543 14.504c-12.316 8.512-23.192 18.9-32.176 30.72Z" filter="url(#google-q)"/><path fill="url(#google-r)" d="M171.099 290.222c-29.683 10.641-34.33 11.023-37.062 29.29a144.806 144.806 0 0 0 16.792 13.984c15.996 11.386 46.766 26.551 86.118 26.551.046 0 .09-.004.137-.004v-59.157l-.094.002c-14.736 0-26.512-3.843-38.585-10.527-2.977-1.648-8.378 2.777-11.123.799-3.786-2.729-12.9 2.35-16.183-.938Z" filter="url(#google-k)"/><path fill="url(#google-s)" d="M219.7 299.023v59.996c5.506.64 11.236 1.028 17.247 1.028 6.026 0 11.855-.307 17.52-.872v-59.748a105.119 105.119 0 0 1-17.477 1.461c-5.932 0-11.7-.686-17.29-1.865Z" filter="url(#google-k)" opacity=".5"/></g></symbol>
  <symbol id="b-g2" viewBox="0 0 24 24"><path fill="#FF492C" d="M12 0a12 12 0 1 0 0 24a12 12 0 0 0 0-24m.122 5.143c.45 0 .9.044 1.342.132l-1.342 2.806C9.962 8.08 8.203 9.84 8.203 12s1.76 3.92 3.92 3.92c.937 0 1.844-.338 2.553-.951l1.483 2.572A6.856 6.856 0 0 1 5.266 12a6.856 6.856 0 0 1 6.856-6.856Zm3.498.49h.026q.639 0 1.101.34q.465.345.466.946c0 .639-.36 1.03-1.035 1.376l-.377.191c-.403.204-.602.385-.657.706h2.05v.85h-3.101v-.144q-.001-.788.314-1.306q.315-.517 1.102-.917l.242-.117c.427-.216.538-.401.538-.625c0-.266-.228-.458-.6-.458c-.44 0-.773.228-1.004.694l-.592-.595q.196-.417.619-.675a1.7 1.7 0 0 1 .908-.266m-2.094 5.388h3.394l1.697 2.937l-1.697 2.94l-1.697-2.94H11.83z"/></symbol>
  <symbol id="b-reddit" viewBox="0 0 216 216"><defs> <radialGradient id="reddit-snoo-radial-gragient" cx="169.75" cy="92.19" r="50.98" fx="169.75" fy="92.19" gradientTransform="matrix(1 0 0 .87 0 11.64)" gradientUnits="userSpaceOnUse"> <stop offset="0" stop-color="#feffff"/> <stop offset=".4" stop-color="#feffff"/> <stop offset=".51" stop-color="#f9fcfc"/> <stop offset=".62" stop-color="#edf3f5"/> <stop offset=".7" stop-color="#dee9ec"/> <stop offset=".72" stop-color="#d8e4e8"/> <stop offset=".76" stop-color="#ccd8df"/> <stop offset=".8" stop-color="#c8d5dd"/> <stop offset=".83" stop-color="#ccd6de"/> <stop offset=".85" stop-color="#d8dbe2"/> <stop offset=".88" stop-color="#ede3e9"/> <stop offset=".9" stop-color="#ffebef"/> </radialGradient> <radialGradient xlink:href="#reddit-snoo-radial-gragient" id="reddit-snoo-radial-gragient-2" cx="47.31" r="50.98" fx="47.31"/> <radialGradient xlink:href="#reddit-snoo-radial-gragient" id="reddit-snoo-radial-gragient-3" cx="109.61" cy="85.59" r="153.78" fx="109.61" fy="85.59" gradientTransform="matrix(1 0 0 .7 0 25.56)"/> <radialGradient id="reddit-snoo-radial-gragient-4" cx="-6.01" cy="64.68" r="12.85" fx="-6.01" fy="64.68" gradientTransform="matrix(1.07 0 0 1.55 81.08 27.26)" gradientUnits="userSpaceOnUse"> <stop offset="0" stop-color="#f60"/> <stop offset=".5" stop-color="#ff4500"/> <stop offset=".7" stop-color="#fc4301"/> <stop offset=".82" stop-color="#f43f07"/> <stop offset=".92" stop-color="#e53812"/> <stop offset="1" stop-color="#d4301f"/> </radialGradient> <radialGradient xlink:href="#reddit-snoo-radial-gragient-4" id="reddit-snoo-radial-gragient-5" cx="-73.55" cy="64.68" r="12.85" fx="-73.55" fy="64.68" gradientTransform="matrix(-1.07 0 0 1.55 62.87 27.26)"/> <radialGradient id="reddit-snoo-radial-gragient-6" cx="107.93" cy="166.96" r="45.3" fx="107.93" fy="166.96" gradientTransform="matrix(1 0 0 .66 0 57.4)" gradientUnits="userSpaceOnUse"> <stop offset="0" stop-color="#172e35"/> <stop offset=".29" stop-color="#0e1c21"/> <stop offset=".73" stop-color="#030708"/> <stop offset="1"/> </radialGradient> <radialGradient xlink:href="#reddit-snoo-radial-gragient" id="reddit-snoo-radial-gragient-7" cx="147.88" cy="32.94" r="39.77" fx="147.88" fy="32.94" gradientTransform="matrix(1 0 0 .98 0 .54)"/> <radialGradient id="reddit-snoo-radial-gragient-8" cx="131.31" cy="73.08" r="32.6" fx="131.31" fy="73.08" gradientUnits="userSpaceOnUse"> <stop offset=".48" stop-color="#7a9299"/> <stop offset=".67" stop-color="#172e35"/> <stop offset=".75"/> <stop offset=".82" stop-color="#172e35"/> </radialGradient> <style> .rd-snoo{stroke-width:0;fill:#ffc49c} </style> </defs> <path fill="#ff4500" stroke-width="0" d="M108 0C48.35 0 0 48.35 0 108c0 29.82 12.09 56.82 31.63 76.37l-20.57 20.57C6.98 209.02 9.87 216 15.64 216H108c59.65 0 108-48.35 108-108S167.65 0 108 0Z"/> <circle cx="169.22" cy="106.98" r="25.22" fill="url(#reddit-snoo-radial-gragient)" stroke-width="0"/> <circle cx="46.78" cy="106.98" r="25.22" fill="url(#reddit-snoo-radial-gragient-2)" stroke-width="0"/> <ellipse cx="108.06" cy="128.64" fill="url(#reddit-snoo-radial-gragient-3)" stroke-width="0" rx="72" ry="54"/> <path fill="url(#reddit-snoo-radial-gragient-4)" stroke-width="0" d="M86.78 123.48c-.42 9.08-6.49 12.38-13.56 12.38s-12.46-4.93-12.04-14.01c.42-9.08 6.49-15.02 13.56-15.02s12.46 7.58 12.04 16.66Z"/> <path fill="url(#reddit-snoo-radial-gragient-5)" stroke-width="0" d="M129.35 123.48c.42 9.08 6.49 12.38 13.56 12.38s12.46-4.93 12.04-14.01c-.42-9.08-6.49-15.02-13.56-15.02s-12.46 7.58-12.04 16.66Z"/> <ellipse cx="79.63" cy="116.37" class="rd-snoo" rx="2.8" ry="3.05"/> <ellipse cx="146.21" cy="116.37" class="rd-snoo" rx="2.8" ry="3.05"/> <path fill="url(#reddit-snoo-radial-gragient-6)" stroke-width="0" d="M108.06 142.92c-8.76 0-17.16.43-24.92 1.22-1.33.13-2.17 1.51-1.65 2.74 4.35 10.39 14.61 17.69 26.57 17.69s22.23-7.3 26.57-17.69c.52-1.23-.33-2.61-1.65-2.74-7.77-.79-16.16-1.22-24.92-1.22Z"/> <circle cx="147.49" cy="49.43" r="17.87" fill="url(#reddit-snoo-radial-gragient-7)" stroke-width="0"/> <path fill="url(#reddit-snoo-radial-gragient-8)" stroke-width="0" d="M107.8 76.92c-2.14 0-3.87-.89-3.87-2.27 0-16.01 13.03-29.04 29.04-29.04 2.14 0 3.87 1.73 3.87 3.87s-1.73 3.87-3.87 3.87c-11.74 0-21.29 9.55-21.29 21.29 0 1.38-1.73 2.27-3.87 2.27Z"/> <path fill="#842123" stroke-width="0" d="M62.82 122.65c.39-8.56 6.08-14.16 12.69-14.16 6.26 0 11.1 6.39 11.28 14.33.17-8.88-5.13-15.99-12.05-15.99s-13.14 6.05-13.56 15.2c-.42 9.15 4.97 13.83 12.04 13.83h.52c-6.44-.16-11.3-4.79-10.91-13.2Zm90.48 0c-.39-8.56-6.08-14.16-12.69-14.16-6.26 0-11.1 6.39-11.28 14.33-.17-8.88 5.13-15.99 12.05-15.99 7.07 0 13.14 6.05 13.56 15.2.42 9.15-4.97 13.83-12.04 13.83h-.52c6.44-.16 11.3-4.79 10.91-13.2Z"/></symbol>
  <symbol id="g-tick" viewBox="0 0 12 12"><path d="M2 6.4 4.8 9 10 3" fill="none" stroke="currentColor" stroke-width="1.3"/></symbol>`

// 1 · the fold: ten example questions (product understanding §7.3). Result per
// assistant, in row order: 2 = named, 2nd · N = named · C = links to your site,
// names others · - = not mentioned
const Q: [string, string][] = [
  ['Feature requests for my small SaaS are scattered across email and chat, which tool lets customers vote on ideas and see our roadmap?', '2-N-C-'],
  ['What’s the cheapest way to put a public roadmap on my software product’s website without paying for every person on my team?', 'NNN--N'],
  ['I’m a solo founder with about two hundred paying customers, which feedback board can I set up in an afternoon without a developer?', '-NC-N-'],
  ['I don’t want customers to sign up just to vote on ideas, which feedback boards let them post and vote without creating an account?', '------'],
  ['I’m a two-person startup with no budget yet, which feedback boards have a free plan that doesn’t run out after a trial?', 'NNN-NN'],
  ['How do I let customers know the feature they asked for has shipped, without emailing each of them by hand?', '------'],
  ['Which feedback and roadmap tools are built by small independent teams, so I get answers from the people who actually make it?', '--C---'],
  ['My B2B customers want to see which of their requests are planned, is there a roadmap tool that lets me keep some boards private?', 'N-N---'],
  ['I’ve tracked feature requests in a spreadsheet for two years, which tool makes it easy to bring in all those ideas and their votes?', '------'],
  ['How much should a small software company expect to pay each month for a feedback board, roadmap and changelog, and which tools are good value?', '---N-N'],]
const WORD: Record<string, [string, string]> = {
  '2': ['named', 'Names you, 2nd'],
  N: ['named', 'Names you'],
  C: ['linked', 'Links to your site, names others'],
  '-': ['none', 'Doesn’t mention you'],
}
// the five assistants, in the order the record reports them
const ENGINES: { id: string; who: ReactNode }[] = [
  { id: 'b-chatgpt', who: 'ChatGPT' },
  { id: 'b-gemini', who: 'Gemini' },
  { id: 'b-perplexity', who: 'Perplexity' },
  { id: 'b-claude', who: 'Claude' },
  { id: 'b-google', who: <span>Google AI Overviews <span className="gloss">the AI answer above Google’s results</span></span> },
]
// the ten-segment index, at the source's own coordinates
const SEGS = [0, 100.9, 201.8, 302.7, 403.6, 504.4, 605.3, 706.2, 807.1, 908]

// The three paid plans are billing.Plans, mirrored in plan.ts under a Go test
// that reads that file (TestThePlanTableMatchesTheApp). The cards take their
// name, price, caps and both conditions — per domain, the annual price — from
// there instead of repeating them. This page is the loudest place the product
// says a price and it was the last surface still saying them by hand: it sold
// a $79 "Starter" linking to a checkout that charged $129. The $79 tier is
// back, by the author's decision of 2026-09-20 (spec/19 §4.1, amended), and
// this time it is a row in the table, so the link and the till agree.
// Only the sentences below are the page's.
const [INDIE, STARTER, COMPANY] = PLANS
// Answers a plan reads each Monday: every question, asked on every engine.
const weekly = (queries: number) => queries * Object.keys(engineLabel).length

const SITE = /^(?:https?:\/\/)?(?:www\.)?([a-z0-9-]+(?:\.[a-z0-9-]+)+)(?:[/?#].*)?$/i
const MAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
// Prerendered in Node at build time (scripts/prerender.mjs), where there is
// no window: a media query nobody can answer is answered "no".
const mq = (q: string) => typeof matchMedia !== 'undefined' && matchMedia(q).matches
const reduced = () => mq('(prefers-reduced-motion: reduce)')

type Err = { msg: string; field?: string }

// The fold's example rating. The dwell is the index segment's own CSS fill
// animation, exactly as on the static page, so hovering the card still pauses
// it; that animation ending is what advances the carousel. Question 1 is
// complete at rest — the arrival plays from question 2 on.
function QuestionRecord() {
  const [auto, setAuto] = useState(() => !reduced())
  const [i, setI] = useState(0)
  const [arrived, setArrived] = useState(false)
  const [out, setOut] = useState(false)
  const [live, setLive] = useState<'off' | 'polite'>('off')
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)

  useEffect(() => () => clearTimeout(timer.current), [])

  const dwellEnded = () => {
    if (!auto) return
    setOut(true)
    timer.current = setTimeout(() => {
      setI((k) => (k + 1) % Q.length)
      setOut(false)
      setArrived(true)
    }, 180)
  }
  // pressing an arrow takes over for good
  const manual = (step: number) => {
    clearTimeout(timer.current)
    setAuto(false)
    setOut(false)
    setLive('polite')
    setI((k) => (k + step + Q.length) % Q.length)
  }

  const [text, marks] = Q[i]
  const cls = ['qrec', 'sheet', auto && 'auto', arrived && 'in', out && 'out'].filter(Boolean).join(' ')

  return (
    <figure className={cls} aria-live={live} aria-roledescription="carousel" aria-label="Example rating for heronboard.com: a buyer question, whether five AI assistants’ answers name it, and the rating’s result">
      <figcaption className="qrec-head">
        <div className="qrec-cap">
        <span className="ui-lbl brand-l">Example rating · <span className="mg you" aria-hidden="true">H</span><span className="you">heronboard.com</span></span>
        <span className="pager">
          <span className="ui-lbl">Question <span data-q="">{i + 1}</span> of <span data-placeholder="free-rating-questions">10</span></span>
          <button type="button" data-prev="" aria-label="Previous question" onClick={() => manual(-1)}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="M10 3.5 5.5 8l4.5 4.5" fill="none" stroke="currentColor" strokeWidth="1.3" /></svg></button>
          <button type="button" data-next="" aria-label="Next question" onClick={() => manual(1)}><svg viewBox="0 0 16 16" aria-hidden="true"><path d="m6 3.5 4.5 4.5L6 12.5" fill="none" stroke="currentColor" strokeWidth="1.3" /></svg></button>
        </span>
        </div>
      <svg className="qindex" viewBox="0 0 1000 12" preserveAspectRatio="none" aria-hidden="true" data-placeholder="free-rating-questions" data-drawn="the free rating's ten example buyer questions (product understanding §7.3), one segment each; questions already shown are filled, the one on screen fills while it is shown">
        {SEGS.map((x, j) => (
          <g key={x} className={'seg' + (j < i ? ' is-done' : j === i ? ' is-active' : '')} onAnimationEnd={dwellEnded}>
            <line className="track" x1={x} x2={x + 92} y1="6" y2="6" vectorEffect="non-scaling-stroke" />
            <rect className="fill" x={x} y="4.5" width="92" height="3" />
          </g>
        ))}
      </svg>
        <p className="ui-lbl q-lbl">Buyer question</p>
        <blockquote className="q" key={i}>{`“${text}”`}</blockquote>
      </figcaption>
        <ul className="answers" key={i}>
          {ENGINES.map((e, j) => {
            const [mark, word] = WORD[marks[j]]
            return <li key={e.id} style={{ '--i': j } as CSSProperties}><span className="who"><svg className="bm" aria-hidden="true"><use href={`#${e.id}`} /></svg>{e.who}</span><span className="res"><svg className="mark" aria-hidden="true"><use href={`#m-${mark}`} /></svg><span className="w">{word}</span></span></li>
          })}
        </ul>
        <dl className="stats" aria-label="The rating’s result">
          <div className="stat"><dd><span className="stat-n">51</span> <span className="ui-mono of">of 100</span></dd><dt className="ui-lbl">Your score</dt><dd className="stat-bar"><svg viewBox="0 0 100 6" preserveAspectRatio="none" role="img" aria-labelledby="fold-sc" data-drawn="§7.8 score 51 of 100: the whole card’s width is the 100, the ink fill is the 51"><title id="fold-sc">51 of 100</title><line className="track" x1="0" x2="100" y1="3" y2="3" vectorEffect="non-scaling-stroke" /><rect className="fill" x="0" y="0" width="51" height="6" /></svg></dd></div>
        </dl>
    </figure>
  )
}

// The rate form, in the fold and in the closing. Errors in words, focus to the
// first invalid field, a submitting state — then the app's own createRating.
// A field error the API returns lands in that field's own .err line, which the
// design already has; an error with no field takes the place of the reassurance
// line under the form, which is the only other room the design leaves.
function RateForm({ formId, ids, preview, terms, onHost, onRate }: {
  formId?: string
  ids: [string, string]
  preview?: boolean
  terms: ReactNode
  onHost?: (v: string) => void
  onRate: (domain: string, email: string, country: string, language: string) => Promise<Err | 'sent' | null>
}) {
  const session = useSession()
  const [siteId, mailId] = ids
  const [site, setSite] = useState('')
  const [mail, setMail] = useState('')
  // The market is inferred from the site unless the visitor opens the picker.
  const [pick, setPick] = useState(false)
  const [country, setCountry] = useState('')
  const [language, setLanguage] = useState('')
  const [bad, setBad] = useState<{ site?: boolean; mail?: boolean }>({})
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<Err | null>(null)
  const [sent, setSent] = useState(false)
  const siteRef = useRef<HTMLInputElement>(null)
  const mailRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (session) setMail((m) => m || session.user.email)
  }, [session])

  const ok = (which: 'site' | 'mail', v: string) => (which === 'site' ? SITE : MAIL).test(v.trim())
  const blur = (which: 'site' | 'mail', v: string) => {
    if (v.trim()) setBad((b) => ({ ...b, [which]: !ok(which, v) }))
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    const bs = !ok('site', site)
    const bm = !ok('mail', mail)
    setBad({ site: bs, mail: bm })
    if (bs || bm) {
      ;(bs ? siteRef : mailRef).current?.focus()
      return
    }
    setBusy(true)
    setErr(null)
    const bad2 = await onRate(site, mail, pick ? country : '', pick ? language : '')
    if (bad2 === 'sent') setSent(true)
    else if (bad2) {
      setErr(bad2)
      setBusy(false)
    }
  }

  const siteMsg = bad.site ? 'Enter a website address, like yoursite.com.' : err?.field === 'domain' ? err.msg : null
  const mailMsg = bad.mail ? 'Enter an email address, like you@yoursite.com.' : err?.field === 'email' ? err.msg : null

  if (sent) {
    const domain = site.trim().replace(/^https?:\/\//i, '').split(/[/?#]/)[0].toLowerCase()
    return (
      <p className="sent" role="status">
        Check your inbox. We sent a link to {mail.trim()}. Open it to start your rating of {domain}. The rating takes about a minute after that.
      </p>
    )
  }

  return (
    <>
      <form id={formId} className="rate" action="/r" method="post" noValidate data-rate="" {...(preview ? { 'data-preview-form': '' } : null)} onSubmit={submit}>
        <div className="field"><label className="lbl" htmlFor={siteId}>Your website</label><input ref={siteRef} id={siteId} name="website" type="text" inputMode="url" autoComplete="url" autoCapitalize="off" spellCheck="false" placeholder="yoursite.com" required aria-describedby={`${siteId}-err`} aria-invalid={siteMsg ? true : undefined} {...(preview ? { 'aria-controls': 'yours' } : null)} value={site} onChange={(e) => { setSite(e.target.value); onHost?.(e.target.value) }} onBlur={(e) => blur('site', e.target.value)} /><p className="err" id={`${siteId}-err`} hidden={!siteMsg}>{siteMsg ?? 'Enter a website address, like yoursite.com.'}</p></div>
        <div className="field"><label className="lbl" htmlFor={mailId}>Your email</label><input ref={mailRef} id={mailId} name="email" type="email" autoComplete="email" placeholder="you@yoursite.com" required aria-describedby={`${mailId}-err`} aria-invalid={mailMsg ? true : undefined} value={mail} onChange={(e) => setMail(e.target.value)} onBlur={(e) => blur('mail', e.target.value)} /><p className="err" id={`${mailId}-err`} hidden={!mailMsg}>{mailMsg ?? 'Enter an email address, like you@yoursite.com.'}</p></div>
        <div className="market">
          {pick
            ? <>
                <span>Measured for</span>
                <select aria-label="Country" value={country} onChange={(e) => { setCountry(e.target.value); if (!e.target.value) setLanguage('') }}>
                  <option value="">Detected from your site</option>
                  {COUNTRIES.map(([code, name]) => <option key={code} value={code}>{name}</option>)}
                </select>
                <select aria-label="Language" value={language} disabled={!country} onChange={(e) => setLanguage(e.target.value)}>
                  <option value="">Site language</option>
                  {LANGUAGES.map(([code, name]) => <option key={code} value={code}>{name}</option>)}
                </select>
              </>
            : <span>Measured for: detected from your site · <button type="button" className="chg" onClick={() => setPick(true)}>change</button></span>}
        </div>
        <button className="btn btn-ink" type="submit" data-primary="" disabled={busy} aria-busy={busy || undefined}>{busy ? 'Rating…' : 'Rate my site'}</button>
      </form>
      {err && err.field !== 'domain' && err.field !== 'email'
        ? <p className="terms is-err" role="alert">{err.msg}</p>
        : <p className="terms">{terms}</p>}
    </>
  )
}

// 2 · how a rating works: pressing a step shows the piece that step produced
// (every title and description stays visible). Under reduced motion nothing
// moves and step 1 stays; on phones each piece sits under its own step, so an
// automatic swap would move the text under the reader's thumb — the steps only
// advance on their own at desktop widths. The dwell is again the pressed box's
// own CSS animation, so hover still pauses it.
const STEPS: { id: string; t: string; d: ReactNode; pane: (on: boolean) => ReactNode }[] = [
  {
    id: 'hw-1', t: 'Reads your site', d: 'We read your homepage and up to ten more pages.',
    pane: (on) => (
      <figure className={'hw-pane' + (on ? ' is-on' : '')} id="hw-1" aria-label="Step 1: pages read on heronboard.com">
        <figcaption className="cap"><span className="lbl">Found on <span className="you">heronboard.com</span></span><span className="lbl">Example</span></figcaption>
        <div className="hw-body">
        <div className="hw-pages">
          <div className="preview hw-page"><p className="pv-text"><span className="pv-def">Feedback boards, a public roadmap and a changelog in one place.</span></p><p className="pv-src ui-mono"><span className="you">heronboard.com</span></p></div>
          <div className="preview hw-page"><p className="pv-text"><span className="pv-def">Customers post ideas and vote for the ones they want most.</span></p><p className="pv-src ui-mono"><span className="you">heronboard.com</span>/boards</p></div>
          <div className="preview hw-page"><p className="pv-text"><span className="pv-def">The free plan has no time limit.</span></p><p className="pv-src ui-mono"><span className="you">heronboard.com</span>/pricing</p></div>
        </div>
        <p className="hw-foot"><svg className="hw-meter" viewBox="0 0 100 3" preserveAspectRatio="none" aria-hidden="true"><rect x="0" y="0" width="100" height="3" /></svg><span className="ui-mono">11 <span className="of">of 11 pages read</span></span></p>
        </div>
      </figure>
    ),
  },
  {
    id: 'hw-2', t: 'Works out what you do', d: 'We note what you sell and who you compete with.',
    pane: (on) => (
      <figure className={'hw-pane' + (on ? ' is-on' : '')} id="hw-2" aria-label="Step 2: what heronboard.com says the business is">
        <figcaption className="cap"><span className="lbl">What your site says you are</span><span className="lbl">Example</span></figcaption>
        <div className="hw-body hw-who">
          <p className="hw-name"><span className="mg mg-lg you" aria-hidden="true">H</span><span className="you-text">Heronboard</span></p>
          <p className="hw-what">Feedback boards, a public roadmap and a changelog, for small software teams of 2 to 15 people.</p>
          <p className="hw-rivals"><span className="ui-lbl">Rivals found</span><span className="brand"><span className="mg mg-lg" aria-hidden="true">R</span>Ridgevote</span><span className="brand"><span className="mg mg-lg" aria-hidden="true">F</span>Ferrylog</span><span className="brand"><span className="mg mg-lg" aria-hidden="true">L</span>Lupinpost</span></p>
        </div>
      </figure>
    ),
  },
  {
    id: 'hw-3', t: 'Writes your buyers’ questions',
    d: <>We write <span data-placeholder="free-rating-questions">ten</span> questions the way a buyer types them.</>,
    pane: (on) => (
      <figure className={'hw-pane' + (on ? ' is-on' : '')} id="hw-3" aria-label="Step 3: the first of the buyer questions">
        <figcaption className="cap"><span className="lbl">Buyer question 1</span><span className="lbl"><span data-placeholder="free-rating-questions">10</span> written</span></figcaption>
        <div className="hw-body hw-ask">
          <p className="hw-bubble">“Feature requests for my small SaaS are scattered across email and chat, which tool lets customers vote on ideas and see our roadmap?”</p>
          <div className="hw-qfoot">
          <svg className="qindex" viewBox="0 0 1000 12" preserveAspectRatio="none" aria-hidden="true" data-placeholder="free-rating-questions" data-drawn="the free rating's ten example buyer questions (product understanding §7.3), one segment each; question 1 filled"><g className="seg is-done"><line className="track" x1="0.0" x2="92.0" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="0.0" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="100.9" x2="192.9" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="100.9" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="201.8" x2="293.8" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="201.8" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="302.7" x2="394.7" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="302.7" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="403.6" x2="495.6" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="403.6" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="504.5" x2="596.5" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="504.5" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="605.4" x2="697.4" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="605.4" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="706.3" x2="798.3" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="706.3" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="807.2" x2="899.2" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="807.2" y="4.5" width="92" height="3" /></g><g className="seg"><line className="track" x1="908.1" x2="1000.1" y1="6" y2="6" vectorEffect="non-scaling-stroke" /><rect className="fill" x="908.1" y="4.5" width="92" height="3" /></g></svg>
            <p className="ui-mono">1 <span className="of">of <span data-placeholder="free-rating-questions">10</span> questions</span></p>
          </div>
        </div>
      </figure>
    ),
  },
  {
    id: 'hw-4', t: 'Asks five AI assistants each one', d: <><span data-placeholder="free-rating-questions">Ten</span> questions to five assistants make <span data-placeholder="free-rating-questions">fifty</span> answers.</>,
    pane: (on) => (
      <figure className={'hw-pane' + (on ? ' is-on' : '')} id="hw-4" aria-label="Step 4: answers that name Heronboard, per assistant" data-drawn="§7.5 per assistant, answers that named Heronboard out of 10 questions: ChatGPT 4, Gemini 3, Perplexity 4, Claude 1, Google AI Overviews 2; each bar a row-scale thin measure, fill k/10 of the track">
        <figcaption className="cap"><span className="lbl">Answers that name <span className="you">Heronboard</span></span><span className="lbl">Out of <span data-placeholder="free-rating-questions">10</span> each</span></figcaption>
        <ul className="per-ai hw-body hw-ai"><li><span className="who"><svg className="bm" aria-hidden="true"><use href="#b-chatgpt" /></svg>ChatGPT</span><svg className="pbar" aria-hidden="true"><line className="track" x1="0" x2="100%" y1="10" y2="10" /><rect className="fill" x="0" y="8.5" width="40%" height="3" /></svg><span className="ui-mono pv">4 <span className="of">of <span data-placeholder="free-rating-questions">10</span></span></span></li><li><span className="who"><svg className="bm" aria-hidden="true"><use href="#b-gemini" /></svg>Gemini</span><svg className="pbar" aria-hidden="true"><line className="track" x1="0" x2="100%" y1="10" y2="10" /><rect className="fill" x="0" y="8.5" width="30%" height="3" /></svg><span className="ui-mono pv">3 <span className="of">of <span data-placeholder="free-rating-questions">10</span></span></span></li><li><span className="who"><svg className="bm" aria-hidden="true"><use href="#b-perplexity" /></svg>Perplexity</span><svg className="pbar" aria-hidden="true"><line className="track" x1="0" x2="100%" y1="10" y2="10" /><rect className="fill" x="0" y="8.5" width="40%" height="3" /></svg><span className="ui-mono pv">4 <span className="of">of <span data-placeholder="free-rating-questions">10</span></span></span></li><li><span className="who"><svg className="bm" aria-hidden="true"><use href="#b-claude" /></svg>Claude</span><svg className="pbar" aria-hidden="true"><line className="track" x1="0" x2="100%" y1="10" y2="10" /><rect className="fill" x="0" y="8.5" width="10%" height="3" /></svg><span className="ui-mono pv">1 <span className="of">of <span data-placeholder="free-rating-questions">10</span></span></span></li><li><span className="who"><svg className="bm" aria-hidden="true"><use href="#b-google" /></svg>Google AI Overviews</span><svg className="pbar" aria-hidden="true"><line className="track" x1="0" x2="100%" y1="10" y2="10" /><rect className="fill" x="0" y="8.5" width="20%" height="3" /></svg><span className="ui-mono pv">2 <span className="of">of <span data-placeholder="free-rating-questions">10</span></span></span></li></ul>
      </figure>
    ),
  },
  {
    id: 'hw-5', t: 'Scores it and ranks the fixes', d: 'We score the answers and rank the top fixes.',
    pane: (on) => (
      <figure className={'hw-pane' + (on ? ' is-on' : '')} id="hw-5" aria-label="Step 5: the score and the top two fixes">
        <figcaption className="cap"><span className="lbl">Your score</span><span className="lbl">Top 2 fixes</span></figcaption>
        <div className="hw-body hw-score">
          <p className="hw-total"><span className="hw-big">51</span><span className="ui-mono of">of 100</span></p>
          <ol className="hw-fixes"><li><span className="ui-mono">+3</span>A page that answers your buyers’ questions</li><li><span className="ui-mono">+2</span>An About page</li></ol>
          <svg className="hw-bar" viewBox="0 0 1000 16" preserveAspectRatio="none" role="img" aria-labelledby="hw5-t" data-drawn="§7.8 score 51 of 100 solid; §7.12 the top two fixes +5 dashed to 56; moment scale"><title id="hw5-t">Score 51 of 100; 56 with the two fixes, a forecast</title><line className="track" x1="0" x2="1000" y1="8" y2="8" vectorEffect="non-scaling-stroke" /><rect className="fill" x="0" y="2" width="510" height="12" /><line className="dash" x1="514" x2="560" y1="8" y2="8" /></svg>
        </div>
      </figure>
    ),
  },
]

function HowItWorks() {
  const [driving, setDriving] = useState(() => reduced() || mq('(max-width: 900px)'))
  const [isAuto, setIsAuto] = useState(false)
  const [on, setOn] = useState(0)
  const ref = useRef<HTMLOListElement>(null)

  useEffect(() => {
    const el = ref.current
    if (driving || !el || !('IntersectionObserver' in window)) return
    const io = new IntersectionObserver((es) => es.forEach((e) => setIsAuto(e.isIntersecting)), { threshold: 0.4 })
    io.observe(el)
    return () => io.disconnect()
  }, [driving])

  // pressing a step takes over for good
  const press = (k: number) => {
    setDriving(true)
    setIsAuto(false)
    setOn(k)
  }
  const dwellEnded = () => {
    if (!driving && isAuto) setOn((k) => (k + 1) % STEPS.length)
  }

  return (
    <ol ref={ref} className={`hw${isAuto ? ' is-auto' : ''}`} data-how="" aria-label="Example: the five steps of a free rating for heronboard.com. Press a step to see what it produced">
      {STEPS.map((s, k) => (
        <li className="hw-step" key={s.id}>
          <button className="hw-btn" type="button" aria-pressed={k === on} aria-controls={s.id} onClick={() => press(k)}><span className="hw-t">{s.t}</span><span className="hw-d">{s.d}</span><span className="hw-prog" aria-hidden="true"><i onAnimationEnd={dwellEnded} /></span></button>
          {s.pane(k === on)}
        </li>
      ))}
    </ol>
  )
}

// 6 · what to fix first: the changes are ranked, so they stack in order —
// pressing a change adds it and every change ranked above it; pressing an added
// change takes it and those after it away. Added steps are dashed ink (a
// forecast), the rest a grey line (what could be earned).
const FIX_CARDS: { pts: number; name: string; title: string; body: ReactNode; gain: string; aim: string }[] = [
  {
    pts: 3,
    name: 'A page that answers your buyers’ questions',
    title: 'Questions about Heronboard',
    body: <ul className="pv-qs"><li>Can customers vote without creating an account?</li><li>How do you keep a public board free of spam?</li><li>Does the free plan run out?</li></ul>,
    gain: 'Adds a question heading and a paragraph AI can quote.',
    aim: 'Aimed at the 3 questions no assistant names you on.',
  },
  {
    pts: 2,
    name: 'An About page',
    title: 'About Heronboard',
    body: <><p className="pv-text"><span className="pv-def">Heronboard makes feedback boards, a public roadmap and a changelog for small software teams of 2 to 15 people.</span></p><p className="pv-text">Customers vote on ideas and hear when they ship.</p></>,
    gain: 'Passes the About page check.',
    aim: 'Aimed at the 3 questions where you’re only a link.',
  },
]

function TrBar() {
  return <svg className="tr-bar" viewBox="0 0 100 24" preserveAspectRatio="none"><line className="tr-track" x1="0" x2="100" y1="12" y2="12" vectorEffect="non-scaling-stroke" /><line className="tr-fill" x1="0" x2="100" y1="12" y2="12" vectorEffect="non-scaling-stroke" /><line className="tr-tick" x1="100" x2="100" y1="0" y2="24" vectorEffect="non-scaling-stroke" /></svg>
}

function Stairs() {
  const [n, setN] = useState(0)
  const [live, setLive] = useState('')

  const upto = (k: number) => FIX_CARDS.slice(0, k).reduce((a, c) => a + c.pts, 0)
  const plots = FIX_CARDS.map((c, k) => {
    const prev = upto(k)
    return { prev, lv: prev + c.pts, on: k < n, score: 51 + prev + c.pts, label: `+${c.pts}` }
  })

  const toggle = (k: number) => {
    const next = k < n ? k : k + 1
    setN(next)
    setLive(next ? `With ${next} of ${FIX_CARDS.length} changes: ${51 + upto(next)} of 100, a forecast.` : 'No changes added: 51 of 100, measured.')
  }

  return (
    <div className={`stairs${n === FIX_CARDS.length ? ' is-all' : ''}`} data-stairs="">
      <figure className="tr" data-drawn="§7.8 score 51 measured (solid); §7.12 the two fixes in rank order as checkpoints on one track: +3 → 54, +2 → 56; an added fix fills its stretch with the forecast dash, the rest stay a grey line">
        <figcaption className="cap"><span className="lbl">Example · <span className="you">heronboard.com</span> · press a fix to add it</span><span className="lbl">Your score counted again with each page added</span></figcaption>
        <div className="tr-track" aria-hidden="true">
          <div className="tr-seg tr-now"><span className="tr-n">51</span><TrBar /><span className="tr-lbl">Today</span></div>
          {plots.map((p) => (
            <div key={p.label} className={`tr-seg${p.on ? ' is-on' : ''}`} data-plot="" style={{ '--prev': p.prev, '--lv': p.lv } as CSSProperties}><span className="tr-n" data-n="">{p.score}</span><TrBar /><span className="tr-lbl">{p.label}</span></div>
          ))}
        </div>
      </figure>
      <ol className="tr-cards" aria-label="Today’s score and the two fixes, ranked">
        {FIX_CARDS.map((c, k) => (
          <li className="tr-card" data-pts={c.pts} key={c.name}>
            <button className="st-btn" type="button" aria-pressed={k < n} onClick={() => toggle(k)}><span className="st-box" aria-hidden="true"><svg><use href="#g-tick" /></svg></span><span className="st-name">{c.name}</span></button>
            <figure className="tr-fig">
              <div className="tr-change"><p className="ui-lbl">What we change</p>
              <div className="preview sheet">
                <p className="pv-bar"><span className="brand"><span className="mg mg-lg you" aria-hidden="true">H</span><span className="ui-name you-text">Heronboard</span></span><span className="ui-lbl">New page</span></p>
                <p className="pv-title">{c.title}</p>
                {c.body}
              </div></div>
              <figcaption className="tr-says"><span className="ui-lbl">What you gain</span><span className="tr-gain"><span className="tr-pts">{`+${c.pts}`}</span><span className="tr-gain-t">{c.gain}</span></span><span className="tr-for">{c.aim}</span></figcaption>
            </figure>
          </li>
        ))}
      </ol>
      <p className="tr-note">We write both pages for you. You, or whoever built your site, publishes them.</p>
      <p className="sr" aria-live="polite" data-st-live="">{live}</p>
    </div>
  )
}

const HOST = /^(?:https?:\/\/)?(?:www\.)?([a-z0-9-]+(?:\.[a-z0-9-]+)+)(?:[/?#].*)?$/i

export default function Landing() {
  const nav = useNavigate()
  const session = useSession()
  // 10 · closing: the result card takes the visitor's own website as they type it
  const [host, setHost] = useState('')
  const [ready, setReady] = useState(false)
  // Where a plan button goes. Signed out it is the sign-up form, carrying the
  // pick in the URL as before. Signed in, that form is the wrong screen: the
  // account exists, so the pick goes straight to their Billing page (which
  // reads it back through pickedPlan). It used to send a signed-in customer to
  // /signup, which showed them the sign-in form as if they were a stranger.
  const planHref = (key: string) => (session ? '/app/billing' : `/signup?plan=${key}`)

  const typed = (v: string) => {
    const t = v.trim()
    const m = t.match(HOST)
    setHost(m ? m[1].toLowerCase() : t ? t.replace(/^(?:https?:\/\/)?(?:www\.)?/i, '').split(/[/?#]/)[0].toLowerCase().slice(0, 40) : '')
    setReady(!!m)
  }

  async function rate(domain: string, email: string, country: string, language: string): Promise<Err | 'sent' | null> {
    try {
      const { slug, existing, shared, confirm } = await createRating(domain, email, country, language)
      // The one number the landing is for: a visitor who arrived and left with
      // a rating running. Neither the website nor the address they typed goes
      // with it — the two flags are about the submission, not the person:
      // whether it produced a new rating or resurfaced one already run, and
      // whether it came from a signed-in customer or a first-time visitor.
      op.track('rating_started', { existing, signed_in: !!session })
      // The rating waits for the emailed link, so the visitor stays here.
      if (confirm) return 'sent'
      // A signed-in customer rating with their own address watches it in the
      // app, where the finished rating attaches itself. Anyone else gets the
      // public page.
      const own = session && !existing && email.trim().toLowerCase() === session.user.email
      nav(own ? '/app' : `/r/${slug}`, { state: { shared } })
      return null
    } catch (x) {
      return x instanceof ApiError ? { msg: x.message, field: x.field } : { msg: 'Network error, please try again.' }
    }
  }

  const shown = host || 'yoursite.com'

  return (
    <div className="wk-landing">
      <svg width="0" height="0" style={{ position: 'absolute' }} aria-hidden="true" focusable="false" dangerouslySetInnerHTML={{ __html: SPRITE }} />

      <SiteHeader session={session} onLanding />

      <main>

      <section id="top" className="fold box" aria-labelledby="fold-h">
        <h1 id="fold-h"><span>When a buyer asks AI who to choose,</span> <span className="meaning">is your business in the answer?</span></h1>
        <p className="lede">Buyers now ask AI who to choose, and the answer names someone. We ask ChatGPT, Gemini, Perplexity, Claude and Google AI Overviews <span data-placeholder="free-rating-questions">ten</span> of your buyers’ questions and show you all <span data-placeholder="free-rating-questions">fifty</span> answers, with their sources.</p>
        <div className="fold-form">
          <RateForm formId="rate" ids={['site', 'email']} terms="Free, no card, about a minute." onRate={rate} />
        </div>

        <QuestionRecord />
      </section>

      <section className="band box" aria-labelledby="band-t">
        <ul className="band-row">
          <li><svg className="bm" aria-hidden="true"><use href="#b-chatgpt" /></svg><span className="band-n">ChatGPT</span></li>
          <li><svg className="bm" aria-hidden="true"><use href="#b-gemini" /></svg><span className="band-n">Gemini</span></li>
          <li><svg className="bm" aria-hidden="true"><use href="#b-perplexity" /></svg><span className="band-n">Perplexity</span></li>
          <li><svg className="bm" aria-hidden="true"><use href="#b-claude" /></svg><span className="band-n">Claude</span></li>
          <li><svg className="bm" aria-hidden="true"><use href="#b-google" /></svg><span className="band-n">Google AI Overviews</span></li>
        </ul>
        <p className="band-cap"><span className="t" id="band-t">Engines we ask</span>. <span data-placeholder="free-rating-questions">Ten</span> questions to each of the five make <span data-placeholder="free-rating-questions">fifty</span> answers. A plan asks them all again every Monday.</p>
      </section>

      <section id="how" className="sec box" aria-labelledby="how-h">
        <div className="frame">
          <p className="label">How a rating works</p>
          <h2 id="how-h"><span>Give us your website.</span> <span className="meaning">In about a minute, you see all fifty answers.</span></h2>
        </div>
        <HowItWorks />
      </section>

      <section id="answers" className="sec box" aria-labelledby="answers-h">
        <div className="frame">
          <p className="label">What we look for</p>
          <h2 id="answers-h"><span>All fifty answers, checked three ways:</span> <span className="meaning">are you in it, how high, and its sources.</span></h2>
        </div>
        <div className="gpt-row">
          <figure className="gpt" aria-labelledby="gpt-cap" data-drawn="§7.11 ChatGPT's example answer to question 1, drawn as ChatGPT's own window: the buyer's question as the user's message; Ridgevote 1st, Heronboard 2nd, Ferrylog 3rd; links used g2.com and ridgevote.com">
            <figcaption className="gpt-bar" id="gpt-cap"><span className="gpt-app"><svg className="bm bm-lg" aria-hidden="true"><use href="#b-chatgpt" /></svg><span className="ui-name">ChatGPT</span><svg className="gpt-chev" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 6.5 8 10.5l4-4" fill="none" stroke="currentColor" strokeWidth="1.3" /></svg></span><span className="ui-lbl">Example answer</span></figcaption>
            <div className="gpt-thread">
              <p className="gpt-user">Feature requests for my small SaaS are scattered across email and chat, which tool lets customers vote on ideas and see our roadmap?</p>
              <ol className="gpt-list">
                <li><span><mark className="nm">Ridgevote</mark>, voting boards with a public roadmap.</span></li>
                <li className="is-you"><span><mark className="nm you">Heronboard</mark>, feedback boards, a roadmap and a changelog.</span></li>
                <li><span><mark className="nm">Ferrylog</mark>, a changelog with an ideas board.</span></li>
              </ol>
              <p className="gpt-src"><span className="brand ui-mono"><svg className="bm" aria-hidden="true"><use href="#b-g2" /></svg>g2.com</span><span className="brand ui-mono"><span className="mg" aria-hidden="true">R</span>ridgevote.com</span></p>
            </div>
            <div className="gpt-compose" aria-hidden="true"></div>
          </figure>
          <ol className="checks" aria-label="The three checks on this answer">
            <li><p className="ck-q">Are you in it?</p><p className="ck-a"><mark className="nm you">Heronboard</mark> Yes, you’re named.</p></li>
            <li><p className="ck-q">How high?</p><p className="ck-a"><span className="ck-rank" aria-hidden="true">2</span> Second of three, after Ridgevote.</p></li>
            <li><p className="ck-q">Which sites did it use?</p><p className="ck-a"><span className="ck-marks" aria-hidden="true"><svg className="bm"><use href="#b-g2" /></svg><span className="mg">R</span></span> G2 and Ridgevote’s own site. Not yours.</p></li>
          </ol>
        </div>
      </section>

      <section id="score" className="sec box" aria-labelledby="score-h">
        <div className="frame">
          <p className="label">Your score</p>
          <h2 id="score-h"><span>One score out of 100:</span> <span className="meaning">the answers you’re in, where you’re listed, how you’re described, whether AI can read your site.</span></h2>
        </div>
        <div className="sc" data-placeholder="free-rating-questions">
          <p className="cap"><span className="lbl">Example · <span className="you">heronboard.com</span></span><span className="lbl">Points</span></p>
          <figure className="sc-whole" aria-label="Your score, 51 of 100 points" data-drawn="§7.8 score 51 of 100: one track of 100 at the full column, the ink fill is the 51 — moment scale; the four parts are the four cards below, each with its own count">
            <figcaption className="sc-top"><span className="big-n">51</span><span className="big-of">of 100</span></figcaption>
            <div className="sc-strip" style={{ '--max': "100", '--got': "51" } as CSSProperties} aria-hidden="true"></div>
          </figure>
          <div className="sc-parts">
            <figure className="sc-part" aria-label="Answers you’re in: 17 of 50 points. One answer that names you, one that only links to your site; each is worth a point.">
              <figcaption className="sc-head"><p className="sc-name">Answers you’re in</p><p className="sc-n num" data-placeholder="free-rating-questions">17 of 50</p></figcaption>
              <ul className="sc-vis sc-ans" aria-label="What one answer earns: an answer that names you, and one that only links to your site">
                <li><span className="sc-state"><svg className="mark" aria-hidden="true"><use href="#m-named" /></svg>Names you</span><p className="sc-quote">“…<mark className="nm you">Heronboard</mark>, a feedback board with a public roadmap.”</p><span className="num">+1</span></li>
                <li><span className="sc-state"><svg className="mark" aria-hidden="true"><use href="#m-linked" /></svg>Only links to your site</span><p className="sc-quote">“…<mark className="nm">Ridgevote</mark>.”<span className="sc-cite ui-mono you-text">heronboard.com in its sources</span></p><span className="num">+1</span></li>
              </ul>
            </figure>
            <figure className="sc-part" aria-label="Listed near the top: 13 of 20 points. What each place in an answer is worth." data-drawn="PRD §6 position weights 1st 1, 2nd .75, 3rd .5, later .25, drawn as bar lengths; the example’s ChatGPT answer lists Heronboard 2nd (§7.11)">
              <figcaption className="sc-head"><p className="sc-name">Listed near the top</p><p className="sc-n num">13 of 20</p></figcaption>
              <div className="sc-vis">
                <ol className="sc-pos">
                  <li><span className="pl ui-mono">1st</span><span className="pn"></span><span className="sc-pbar" style={{ '--w': "1" } as CSSProperties}></span></li>
                  <li><span className="pl ui-mono">2nd</span><span className="pn you-text">You</span><span className="sc-pbar is-you" style={{ '--w': ".75" } as CSSProperties}></span></li>
                  <li><span className="pl ui-mono">3rd</span><span className="pn"></span><span className="sc-pbar" style={{ '--w': ".5" } as CSSProperties}></span></li>
                  <li><span className="pl ui-mono">Later</span><span className="pn"></span><span className="sc-pbar" style={{ '--w': ".25" } as CSSProperties}></span></li>
                </ol>
              </div>
            </figure>
            <figure className="sc-part" aria-label="Described like your site: 13 of 15 points." data-drawn="§7.6 accuracy on the example run — one answer that describes you as your site does and one that gets a fact wrong: ChatGPT’s answer (§7.11) matches, Gemini’s 14-day-trial claim contradicts the site’s pricing line; PRD §6 accuracy ok 1, partial .5">
              <figcaption className="sc-head"><p className="sc-name">Described like your site</p><p className="sc-n num">13 of 15</p></figcaption>
              <div className="sc-vis sc-claim">
                <ul className="sc-cl" aria-label="Two answers that name you, each checked against your own site">
                  <li>
                    <p className="brand"><svg className="bm" aria-hidden="true"><use href="#b-chatgpt" /></svg>ChatGPT said</p><p className="sc-true">Heronboard, feedback boards, a roadmap and a changelog.</p>
                    <p className="sc-verdict">Matches your site. Counts in full.</p>
                  </li>
                  <li>
                    <p className="brand"><svg className="bm" aria-hidden="true"><use href="#b-gemini" /></svg>Gemini said</p><p className="sc-wrong">The free plan ends after a 14‑day trial.</p>
                    <p className="sc-said">Your site says</p><p className="sc-true">The free plan has no time limit.</p>
                    <p className="sc-verdict">One fact wrong. Counts half.</p>
                  </li>
                </ul>
                <p className="sc-res">Every answer that names you gets checked against your site, on all five assistants.</p>
              </div>
            </figure>
            <figure className="sc-part" aria-label="Easy for AI to read: 8 of 15 points.">
              <figcaption className="sc-head"><p className="sc-name">Easy for AI to read</p><p className="sc-n num">8 of 15</p></figcaption>
              <div className="sc-vis sc-ck">
                <div className="sc-ckcol">
                  <p className="ui-lbl ck-h">Passed</p>
                  <ul className="sc-checks" aria-label="Checks your site passes">
                    <li className="is-on"><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg><span>Robots.txt, the file that lets assistants read your site</span></li>
                    <li className="is-on"><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg><span>Words that show without JavaScript</span></li>
                    <li className="is-on"><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg><span>A homepage that says what you do</span></li>
                  </ul>
                </div>
                <div className="sc-ckcol">
                  <p className="ui-lbl ck-h">Missing</p>
                  <ul className="sc-checks" aria-label="Checks your site is missing">
                    <li><span className="sc-box" aria-hidden="true"></span><span>An About page</span></li>
                    <li><span className="sc-box" aria-hidden="true"></span><span>A question heading</span></li>
                    <li><span className="sc-box" aria-hidden="true"></span><span>A paragraph AI can quote</span></li>
                  </ul>
                </div>
                <p className="sc-res">Assistants’ crawlers read your site, and most of them don’t run JavaScript.</p>
              </div>
            </figure>
          </div>
          <p className="sc-sum">The four parts add up to your score: <span className="sc-add">17 + 13 + 13 + 8 = 51</span> of 100.</p>
        </div>
      </section>

      <section id="rivals" className="sec box" aria-labelledby="rivals-h">
        <div className="frame">
          <p className="label">Named instead of you</p>
          <h2 id="rivals-h"><span>Ridgevote is named in 28 of 50 answers.</span> <span className="meaning">You, in 17.</span></h2>
        </div>
        <div className="rv">
          <div className="rv-left">
            <figure className="gpt gpt-sm" aria-labelledby="rv-cap" data-drawn="§7.14 question 6, lost: ChatGPT's answer recommends Ridgevote and uses ridgevote.com and g2.com; Heronboard is not named (4 of 6 assistants name Ridgevote on it, none name Heronboard)">
              <figcaption className="gpt-bar" id="rv-cap"><span className="gpt-app"><svg className="bm bm-lg" aria-hidden="true"><use href="#b-chatgpt" /></svg><span className="ui-name">ChatGPT</span></span><span className="ui-lbl">Example · a question you lose</span></figcaption>
              <div className="gpt-thread">
                <p className="gpt-user">How do I let customers know the feature they asked for has shipped, without emailing each of them by hand?</p>
                <p className="gpt-text">To tell customers when a feature they asked for has shipped, a common pick is <mark className="nm">Ridgevote</mark>.</p>
                <p className="gpt-src"><span className="brand ui-mono"><span className="mg" aria-hidden="true">R</span>ridgevote.com</span><span className="brand ui-mono"><svg className="bm" aria-hidden="true"><use href="#b-g2" /></svg>g2.com</span></p>
              </div>
            </figure>
            <p className="rv-miss"><span className="brand"><span className="mg mg-lg you" aria-hidden="true">H</span><span className="you-text">Heronboard</span></span><span className="res"><svg className="mark" aria-hidden="true"><use href="#m-none" /></svg>Not in this answer</span><span className="rv-miss-w">Four of five assistants name Ridgevote here. None name you.</span></p>
          </div>
          <figure className="vs" data-placeholder="free-rating-questions" aria-label="Answers that name each, of 50">
            <div className="vs-row">
              <p className="vs-name"><span className="mg mg-xl" aria-hidden="true">R</span><span>Ridgevote</span></p>
              <p className="vs-n" aria-hidden="true"><span className="sd-n">28</span></p>
              <svg className="side-bar" role="img" aria-labelledby="pb-1" data-placeholder="free-rating-questions" data-drawn="§7.9 Ridgevote named in 28 of 50 answers, on 9 of 10 questions: fill 28/50 of the track; both rows share the 0–50 scale"><title id="pb-1">Ridgevote, named in 28 of 50 answers, on 9 of 10 questions</title><line className="track" x1="0" x2="100%" y1="6" y2="6" /><rect className="fill" x="0" y="0" width="56%" height="12" /></svg>
              <p className="ui-lbl vs-q" aria-hidden="true">On 9 of <span data-placeholder="free-rating-questions">10</span> questions</p>
            </div>
            <div className="vs-row is-you">
              <p className="vs-name"><span className="mg mg-xl you" aria-hidden="true">H</span><span>You</span><span className="vs-sub">Heronboard</span></p>
              <p className="vs-n" aria-hidden="true"><span className="sd-n">17</span></p>
              <svg className="side-bar" role="img" aria-labelledby="pb-2" data-placeholder="free-rating-questions" data-drawn="§7.9 Heronboard named in 17 of 50 answers, on 6 of 10 questions: fill 17/50 of the track; both rows share the 0–50 scale"><title id="pb-2">You, Heronboard, named in 17 of 50 answers, on 6 of 10 questions</title><line className="track" x1="0" x2="100%" y1="6" y2="6" /><rect className="fill" x="0" y="0" width="34%" height="12" /></svg>
              <p className="ui-lbl vs-q" aria-hidden="true">On 6 of <span data-placeholder="free-rating-questions">10</span> questions</p>
            </div>
          </figure>
        </div>
        <div className="sites-row">
          <p className="sites-lbl"><span className="lbl">The sites these answers used</span><span className="lbl">Answers, of <span data-placeholder="free-rating-questions">50</span></span></p>
          <figure className="sites" aria-label="The sites the 50 answers used: g2.com 17, reddit.com 13, ridgevote.com 11, and your site heronboard.com 6" data-placeholder="free-rating-questions" data-drawn="§7.10 the sites the 50 answers used: g2.com 17, reddit.com 13, ridgevote.com 11 (a rival’s own site), heronboard.com 6 (your site). Each bar runs k/50 of the figure’s width from the same left edge and carries its host at its end; yours is the short one. One answer can use several sites, so the bars are four counts on one scale, not parts of a whole">

          <ol className="site-row"><li style={{ '--w': ".34" } as CSSProperties}><span className="brand host"><svg className="bm" aria-hidden="true"><use href="#b-g2" /></svg><span>g2.com</span></span><span className="st-tag">Review site</span><span className="sv-track" aria-hidden="true"><span className="sv-bar"></span></span><span className="num sv">17</span></li><li style={{ '--w': ".26" } as CSSProperties}><span className="brand host"><svg className="bm" aria-hidden="true"><use href="#b-reddit" /></svg><span>reddit.com</span></span><span className="st-tag">Forum</span><span className="sv-track" aria-hidden="true"><span className="sv-bar"></span></span><span className="num sv">13</span></li><li style={{ '--w': ".22" } as CSSProperties}><span className="brand host"><span className="mg" aria-hidden="true">R</span><span>ridgevote.com</span></span><span className="st-tag">Ridgevote’s own site</span><span className="sv-track" aria-hidden="true"><span className="sv-bar"></span></span><span className="num sv">11</span></li><li className="is-you" style={{ '--w': ".12" } as CSSProperties}><span className="brand host"><span className="mg you" aria-hidden="true">H</span><span className="you">heronboard.com</span></span><span className="st-tag">Your site</span><span className="sv-track" aria-hidden="true"><span className="sv-bar"></span></span><span className="num sv">6</span></li></ol>
        </figure>
        </div>
      </section>

      <section id="fixes" className="sec box" aria-labelledby="fixes-h">
        <div className="frame">
          <p className="label">What to fix first</p>
          <h2 id="fixes-h"><span>Two changes, ranked by what they’d add.</span> <span className="meaning">Add one and watch the forecast climb.</span></h2>
        </div>
        <Stairs />
      </section>

      <section id="plan" className="sec box" aria-labelledby="plan-h">
        <div className="frame">
          <p className="label">What the plan adds</p>
          <h2 id="plan-h"><span>No one checks fifty answers a week by hand.</span> <span className="meaning">We do, every Monday, with their sources.</span></h2>
        </div>
        <div className="mo">
          <div className="cap wk-cap"><span className="lbl">Example · <span className="you">heronboard.com</span></span><span className="lbl">What moved, not why</span></div>
          <ol className="mo-week">
            <li className="mo-step">
              <h3 className="mo-st"><span className="mo-day ui-lbl">Mon</span>Every Monday, we ask again</h3>
              <p className="mo-sd">All five AI assistants get your buyer questions again. <span data-placeholder="free-rating-questions">Ten</span> questions make <span data-placeholder="free-rating-questions">fifty</span> answers, and we note who wins each one and which sites it used.</p>
              <ul className="mo-vis wk-ask" aria-label="All five AI assistants"><li className="brand"><svg className="bm" aria-hidden="true"><use href="#b-chatgpt" /></svg><span className="ui-mono">ChatGPT</span><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg></li><li className="brand"><svg className="bm" aria-hidden="true"><use href="#b-gemini" /></svg><span className="ui-mono">Gemini</span><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg></li><li className="brand"><svg className="bm" aria-hidden="true"><use href="#b-perplexity" /></svg><span className="ui-mono">Perplexity</span><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg></li><li className="brand"><svg className="bm" aria-hidden="true"><use href="#b-claude" /></svg><span className="ui-mono">Claude</span><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg></li><li className="brand"><svg className="bm" aria-hidden="true"><use href="#b-google" /></svg><span className="ui-mono">Google AI Overviews</span><svg className="tick" aria-hidden="true"><use href="#g-tick" /></svg></li></ul>
            </li>
            <li className="mo-step">
              <h3 className="mo-st"><span className="mo-day ui-lbl">Mon</span>You get one email</h3>
              <p className="mo-sd">Your new score, what moved, and the fixes to make next.</p>
              <figure className="mo-vis mail sheet">
                <p className="mail-row"><span className="ui-lbl">Subject</span><span className="mail-subj">Heronboard: 58 this week, up 2</span></p>
                <p className="mail-body">Your FAQ page’s questions now get you named in <span className="you-text nb">2 of 18 answers</span>, up from 0.</p>
                <p className="mail-foot"><span className="mail-link">Open your dashboard</span></p>
              </figure>
            </li>
            <li className="mo-step">
              <h3 className="mo-st"><span className="mo-day ui-lbl">Any day</span>You mark a fix done</h3>
              <p className="mo-sd">We note where its questions stood that day, then watch them.</p>
              <figure className="mo-vis wk-done"><p className="wk-fix"><span className="st-box is-on" aria-hidden="true"><svg><use href="#g-tick" /></svg></span><span className="st-name">A page that answers your buyers’ questions</span><span className="ui-mono of">Done 26 Aug</span></p><p className="wk-fix is-open"><span className="st-box" aria-hidden="true"></span><span className="st-name">An About page</span><span className="ui-mono of">+2</span></p></figure>
            </li>
            <li className="mo-step mo-again"><p className="mo-day ui-lbl">Mon · and round again</p></li>
          </ol>
          <div className="mo-month">
            <p className="mo-t">And the score moves<span className="ui-lbl">Score out of 100</span></p>
            <ol className="runs" data-drawn="PRD §7.3 (every Monday the site is asked again and the email carries the score and what moved) drawn on the worked example this section already shows — Heronboard, “58 this week, up 2”, the FAQ page done 26 Aug: five runs, one row each, 51 on 18 Aug (the free rating) then 52, 55, 56, 58 on the Mondays to 14 Sep. The two fix weeks carry the gains the fix cards forecast (PRODUCT.md §6: one signal weight unit is one score point, so question-shaped heading 1.5 + citable paragraph 1.5 = +3 for the FAQ page, entity/about page 2 = +2 for the About page); the two weeks with nothing published move +1 each, inside the four-point run-to-run variance PRODUCT.md §6 states. Every row is the same 0–100 measure the score section uses: a 1px track for the 100, a 12px ink fill to the 51 it started at, a 12px teal fill from 51 to that run’s score, with the run date on the left, what changed that week beside it, the score at the end of its own bar and that week’s gain — this run minus the run before it, not the total since the free rating — after it.">
              <li className="run"><span className="run-d ui-lbl">18 Aug</span><span className="run-w">Your free rating</span><svg className="run-bar" viewBox="0 0 100 44" preserveAspectRatio="none" aria-hidden="true"><line className="run-track" x1="0" x2="100" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-was" x1="0" x2="51" y1="22" y2="22" vectorEffect="non-scaling-stroke" /></svg><span className="run-n">51</span></li>
              <li className="run"><span className="run-d ui-lbl">24 Aug</span><span className="run-w">No new page; answers moved</span><svg className="run-bar" viewBox="0 0 100 44" preserveAspectRatio="none" aria-hidden="true"><line className="run-track" x1="0" x2="100" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-was" x1="0" x2="51" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-up" x1="51" x2="52" y1="22" y2="22" vectorEffect="non-scaling-stroke" /></svg><span className="run-n">52</span><span className="run-gain">+1</span></li>
              <li className="run"><span className="run-d ui-lbl">31 Aug</span><span className="run-w">Your FAQ page went live</span><svg className="run-bar" viewBox="0 0 100 44" preserveAspectRatio="none" aria-hidden="true"><line className="run-track" x1="0" x2="100" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-was" x1="0" x2="51" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-up" x1="51" x2="55" y1="22" y2="22" vectorEffect="non-scaling-stroke" /></svg><span className="run-n">55</span><span className="run-gain">+3</span></li>
              <li className="run"><span className="run-d ui-lbl">7 Sep</span><span className="run-w">No new page; answers moved</span><svg className="run-bar" viewBox="0 0 100 44" preserveAspectRatio="none" aria-hidden="true"><line className="run-track" x1="0" x2="100" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-was" x1="0" x2="51" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-up" x1="51" x2="56" y1="22" y2="22" vectorEffect="non-scaling-stroke" /></svg><span className="run-n">56</span><span className="run-gain">+1</span></li>
              <li className="run"><span className="run-d ui-lbl">14 Sep</span><span className="run-w">Your About page went live</span><svg className="run-bar" viewBox="0 0 100 44" preserveAspectRatio="none" aria-hidden="true"><line className="run-track" x1="0" x2="100" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-was" x1="0" x2="51" y1="22" y2="22" vectorEffect="non-scaling-stroke" /><line className="run-up" x1="51" x2="58" y1="22" y2="22" vectorEffect="non-scaling-stroke" /></svg><span className="run-n">58</span><span className="run-gain">+2</span></li>
            </ol>
            <p className="mo-note">Seven points in four weeks, five of them in the two weeks a new page went live.</p>
          </div>
        </div>
      </section>

      <section id="pricing" className="sec box" aria-labelledby="pricing-h">
        <div className="frame">
          <p className="label">Pricing</p>
          <h2 id="pricing-h"><span>Your first rating is free.</span> <span className="meaning">Plans start at {INDIE.price}.</span></h2>
        </div>
        <div className="prices">
          <div className="price">
            <h3 className="price-lbl"><span className="lbl">{INDIE.name}</span></h3>
            <p className="amount">{amount(INDIE.price)} <span className="amount-per">{period(INDIE)}</span></p>
            <p className="price-sum">For one product. Asked again every Monday, with the fixes written for you.</p>
            <ul className="includes">
              <li><span className="inc-k">Buyer questions</span><span className="inc-v">{INDIE.queries}</span></li>
              <li><span className="inc-k">Rivals</span><span className="inc-v">Up to {INDIE.rivals}, you choose</span></li>
              <li><span className="inc-k">AI assistants</span><span className="inc-v">{allEngines}</span></li>
              <li><span className="inc-k">Answers a week</span><span className="inc-v">{weekly(INDIE.queries)}, with sources</span></li>
            </ul>
            <RouterLink className={`btn btn-${INDIE.key === PICK ? 'ink' : 'line'}`} to={planHref(INDIE.key)} onClick={() => rememberPlan(INDIE.key)}>Start at {amount(INDIE.price)}</RouterLink>
          </div>
          {/* The emphasised tier carries the field, the ink hairline and the
              ink button (PRODUCT.md, 2026-09-20, second entry). No badge: the
              emphasis marks the plan without telling the readers of the other
              two that they are choosing wrong, and the three summary lines
              are the ladder that gives it its reason.
              Which tier that is now comes from `PICK` rather than from which
              div this is, because the Billing page emphasises the same one and
              two hardcoded middles is how the two pages come to disagree. */}
          <div className={`price${STARTER.key === PICK ? ' is-pick' : ''}`}>
            <h3 className="price-lbl"><span className="lbl">{STARTER.name}</span></h3>
            <p className="amount">{amount(STARTER.price)} <span className="amount-per">{period(STARTER)}</span></p>
            <p className="price-sum">For a product with more than one kind of buyer, and more of their questions.</p>
            <ul className="includes">
              <li><span className="inc-k">Buyer questions</span><span className="inc-v">{STARTER.queries}</span></li>
              <li><span className="inc-k">Rivals</span><span className="inc-v">Up to {STARTER.rivals}, you choose</span></li>
              <li><span className="inc-k">AI assistants</span><span className="inc-v">{allEngines}</span></li>
              <li><span className="inc-k">Answers a week</span><span className="inc-v">{weekly(STARTER.queries)}, with sources</span></li>
            </ul>
            <RouterLink className={`btn btn-${STARTER.key === PICK ? 'ink' : 'line'}`} to={planHref(STARTER.key)} onClick={() => rememberPlan(STARTER.key)}>Start at {amount(STARTER.price)}</RouterLink>
          </div>
          <div className="price">
            <h3 className="price-lbl"><span className="lbl">{COMPANY.name}</span></h3>
            <p className="amount">{amount(COMPANY.price)} <span className="amount-per">{period(COMPANY)}</span></p>
            {/* The annual price is named, not buttoned, exactly as the Billing
                page names it: Polar sells a year as a product of its own and
                that product does not exist yet, so a second button here would
                be a 503 with a price on it. */}
            <p className="price-sum">For a company, and the rivals taking its answers.{COMPANY.yearPrice ? ` Or ${COMPANY.yearPrice}, by email.` : ''}</p>
            <ul className="includes">
              <li><span className="inc-k">Buyer questions</span><span className="inc-v">Up to {COMPANY.queries}</span></li>
              <li><span className="inc-k">Rivals</span><span className="inc-v">Up to {COMPANY.rivals}, you choose</span></li>
              <li><span className="inc-k">AI assistants</span><span className="inc-v">{allEngines}</span></li>
              <li><span className="inc-k">Answers a week</span><span className="inc-v">Up to {weekly(COMPANY.queries)}, with sources</span></li>
            </ul>
            <RouterLink className={`btn btn-${COMPANY.key === PICK ? 'ink' : 'line'}`} to={planHref(COMPANY.key)} onClick={() => rememberPlan(COMPANY.key)}>Start at {amount(COMPANY.price)}</RouterLink>
          </div>
        </div>
      </section>

      <section id="questions" className="sec box qs" aria-labelledby="questions-h">
        <div className="frame qs-head">
          <p className="label">Questions</p>
          <h2 id="questions-h"><span>Before you rate your site,</span> <span className="meaning">the short answers.</span></h2>
          <p className="qs-esc">Still unsure? Your first rating is free. <a href="#closing">Rate your site.</a></p>
        </div>
        <dl className="faq">
          <div className="faq-q"><dt>What do I need to start?</dt><dd>Your website and an email address, no card. You get one rating per website every 30&nbsp;days, and it takes about a minute.</dd></div>
          <div className="faq-q"><dt>Why not type the question into ChatGPT myself?</dt><dd>You would get one answer, from one assistant, at one moment; ask again tomorrow and the wording changes. We ask all five assistants your <span data-placeholder="free-rating-questions">ten</span> buyer questions and show you all <span data-placeholder="free-rating-questions">fifty</span> answers, so you see a measurement rather than one reading. A plan does it again every Monday; by hand, that is <span data-placeholder="free-rating-questions">fifty</span> prompts and <span data-placeholder="free-rating-questions">fifty</span> answers to read and log each week.</dd></div>
          <div className="faq-q"><dt>Are the points guaranteed?</dt><dd>No, they are a forecast from your answers and site. Assistants word their answers a little differently each time they are asked, so two ratings of one site on the same day can differ by about 4&nbsp;points.</dd></div>
          <div className="faq-q"><dt>What is the difference between recommended, named and cited?</dt><dd>Recommended means an assistant names you before anyone else. Named means it writes your business into its answer. Cited means it links your site as a source. The score counts named or cited.</dd></div>
          <div className="faq-q"><dt>What does “described like your site” mean?</dt><dd>Whether what an assistant says about you matches your own site. A description that gets everything right counts in full, one with a wrong fact counts half, and a wrong one counts nothing. You see the claim beside your site’s own line.</dd></div>
          <div className="faq-q"><dt>What does {amount(COMPANY.price)} buy, and what does it not?</dt><dd>One website, up to {COMPANY.queries} buyer questions and {COMPANY.rivals} rivals, asked on all five assistants every Monday, with the pages assistants cite read for you and every answer exported as a spreadsheet. It does not cover a second website, extra seats, or runs every day.</dd></div>
          <div className="faq-q"><dt>Can I cancel a plan?</dt><dd>Yes, on your billing page, which our payment provider runs. It also shows when your paid period ends.</dd></div>
          <div className="faq-q"><dt>Who’s behind this?</dt><dd>An independent product, built by a small team. Who runs it and how a rating is made are on the <a href="/about">about page</a>.</dd></div>
        </dl>
      </section>

      <section id="closing" className="sec box closing" aria-labelledby="closing-h">
        <div className="close-grid">
          <div className="close-act">
            <h2 id="closing-h"><span>Is your business in the answer?</span> <span className="meaning">Find out in about a minute.</span></h2>
            <RateForm ids={['site-2', 'email-2']} preview terms={<>Free, no card. One per website every 30&nbsp;days.</>} onHost={typed} onRate={rate} />
          </div>
          <figure className="yours sheet" id="yours" aria-labelledby="yours-cap">
            <figcaption className="qrec-cap" id="yours-cap"><span className="ui-lbl brand-l">Your rating · <span className="mg you" aria-hidden="true">{(host || 'y')[0].toUpperCase()}</span><span className="you" data-host="">{shown}</span></span><span className="ui-lbl" data-state="">{ready ? 'Ready to ask' : 'Not asked yet'}</span></figcaption>
            <p className="yours-q">Is <span className="you-text" data-host="">{shown}</span> in the answer?</p>
            <ul className="answers yours-rows">{ENGINES.map((e) => (
              <li key={e.id}><span className="who"><svg className="bm" aria-hidden="true"><use href={`#${e.id}`} /></svg>{e.id === 'b-google' ? 'Google AI Overviews' : e.who}</span><span className="res yours-wait">{ready ? 'Ready' : '?'}</span></li>
            ))}</ul>
            <dl className="stats yours-stats">
              <div className="stat"><dt className="ui-lbl">Answers you’re in</dt><dd><span className="stat-n">?</span> <span className="ui-mono of">of <span data-placeholder="free-rating-questions">50</span></span></dd></div>
              <div className="stat"><dt className="ui-lbl">Your score</dt><dd><span className="stat-n">?</span> <span className="ui-mono of">of 100</span></dd></div>
            </dl>
          </figure>
        </div>
      </section>
      </main>

      <SiteFooter onLanding />
    </div>
  )
}
