// Decorative landscape. All paths share a fixed viewBox so the scene can crop on phones.
export function StudyLandscape() {
  return (
    <svg
      className="p-landscape"
      aria-hidden="true"
      viewBox="0 0 700 220"
      preserveAspectRatio="xMaxYMid slice"
    >
      <defs>
        <linearGradient id="mist" x2="0" y2="1">
          <stop stopColor="#bce1d6" />
          <stop offset=".78" stopColor="#fff5d4" />
        </linearGradient>
        <linearGradient id="lake" x2="0" y2="1">
          <stop stopColor="#e0eee0" />
          <stop offset="1" stopColor="#88c6b9" />
        </linearGradient>
        <linearGradient id="fade">
          <stop stopColor="#e6f3ec" />
          <stop offset="1" stopColor="#e6f3ec" stopOpacity="0" />
        </linearGradient>
        <path
          id="fir"
          d="M0 0l-5 14 3-1-7 12 5-2-8 14 6-2-9 14 13-2v7h4v-7l13 2-9-14 6 2-8-14 5 2-7-12 3 1Z"
        />
        <g id="grove">
          <use href="#fir" transform="translate(0 17) scale(.68)" />
          <use href="#fir" x="13" />
          <use href="#fir" transform="translate(27 12) scale(.78)" />
        </g>
      </defs>
      <path fill="url(#mist)" d="M0 0H700V220H0z" />
      <circle cx="462" cy="84" r="48" fill="#ffcf7a" />
      <g fill="#fffff4" opacity=".8">
        <path d="M154 66q12-8 26-6 8-15 26-10 23-30 53 2 22-4 32 9l29 5zM480 63l31-5q8-13 29-10 23-25 48 0 24-6 36 9l31 6zM266 93l45-5q12-16 31-4 19-1 29 9z" />
      </g>
      <path
        fill="#a2cabc"
        d="M0 116l135-28 75 11 51-14 56 20 67-27 62 35 46-18 35 9 82-37 91 24v90H0z"
      />
      <path
        fill="#75b3a3"
        d="M0 146l142-30 70 4 80-28 94 35 55-11 30 3 79-19 82 24 68-12v39H0z"
      />
      <path
        fill="#539c8d"
        d="M700 91Q610 82 540 125l-80 22h240zM0 136l164-26q68-17 133 8l114 31H0z"
      />
      <path fill="url(#lake)" d="M0 146H700V220H0z" />
      <path
        fill="#fff2cc"
        d="M421 149h81l-28 4 15 2-69 1 27-3zm8 12h55l-15 3h-51zm-28 10h50l-25 2h-24zm-11 12h44l-29 3z"
      />
      <path
        stroke="#eff7ea"
        strokeWidth="2"
        d="M276 157h56m157 5h22m-197 18h29m8 12h37m-6 11h48m11-32h23"
      />
      <g fill="#357e70">
        <path d="M700 116q-42-12-105 15l-81 22 186 12zM0 129q183-31 281 10l82 21H0z" />
        <use href="#grove" transform="translate(570 118) scale(.55)" />
        <use href="#grove" transform="translate(585 109) scale(.72)" />
        <use href="#grove" transform="translate(255 111) scale(.67)" />
      </g>
      <path
        fill="#78a976"
        d="M700 126q-110 19-146 47l-151 47h297zM0 112q154 3 209 45l169 63H0z"
      />
      <path
        fill="#39816b"
        d="M700 153q-164 5-253 67h253zM0 135q154 10 207 43l133 42H0z"
      />
      <g fill="#225e53">
        <use href="#grove" transform="translate(593 98) scale(1.55)" />
        <use href="#grove" transform="translate(546 137) scale(.94)" />
        <use href="#grove" transform="translate(164 96) scale(1.5)" />
        <path d="M700 171q-69-3-206 49h206z" />
      </g>
      <g fill="#114e45">
        <use href="#grove" transform="translate(640 49) scale(2.9)" />
        <use href="#grove" transform="translate(590 144) scale(1.6)" />
        <path d="M700 184q-89-2-144 36h144z" />
      </g>
      <path
        fill="none"
        stroke="#225e53"
        strokeLinecap="round"
        strokeWidth="2.3"
        d="M336 48q6 0 10 6 3-8 12-9m14-10q6 0 9 5 3-7 10-7m-11 30q5-1 8 4 2-6 8-6"
      />
      <path fill="url(#fade)" d="M0 0h318v222H0z" />
    </svg>
  )
}
