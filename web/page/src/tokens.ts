// The colours and the sizes of text, each under the name of what it is for. The page, the 完成イメージ and the character all use these, so a value changed in tokens.json reaches every one of them.
import tokens from '../../../internal/format/tokens.json' with {type:'json'}
export const css=`:root{${[...tokens.colors.map(t=>`--${t.key}:${t.value}`),...tokens.sizes.map(t=>`--${t.key}:${t.value}px`)].join(';')}}`
