// The person and Claude, as the parts of a picture. The page draws them, and so do the parts for a 完成イメージ (picture/).
/** 20 wide, centred on 0,0 */
export const faces=[`<circle r="10" fill="var(--skin)"/><path d="M-10 0A10 10 0 0 1 10 0Q4-1 1-5Q-3-1-10 0Z" fill="var(--hair)"/><circle cx="-3.500" cy="2.500" r="1.300" fill="var(--face)"/><circle cx="3.500" cy="2.500" r="1.300" fill="var(--face)"/><path d="M-2.500 5.500Q0 7.500 2.500 5.500" stroke="var(--face)" stroke-width="1.300" fill="none" stroke-linecap="round"/>`,
`<path d="M-6-9H6a4 4 0 0 1 4 4V3a4 4 0 0 1-4 4H0L-5 11V7H-6a4 4 0 0 1-4-4V-5a4 4 0 0 1 4-4Z" fill="var(--main)"/><circle cx="-3.500" cy="-2" r="1.500" fill="var(--cream)"/><circle cx="3.500" cy="-2" r="1.500" fill="var(--cream)"/><path d="M-2.500 2Q0 4 2.500 2" stroke="var(--cream)" stroke-width="1.400" fill="none" stroke-linecap="round"/>`]
/** About 50 x 46, feet on 0,0 */
export const people=[`<path d="M-21 0Q-21-17-7-18H7Q21-17 21 0Z" fill="var(--cloth)"/><path d="M-6-18Q0-11 6-18" fill="var(--skin)"/><g transform="translate(0 -29) scale(1.45)">${faces[0]}</g>`,`<g transform="translate(0 -21) scale(2.05)">${faces[1]}</g>`]
