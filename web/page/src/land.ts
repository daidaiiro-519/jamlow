// The landscape of a card is drawn for 360px, the width of a phone. From 450px on it does not grow any more: the way becomes longer instead, so that its stops keep their size beside the character and the names.
export const longer=(width:number)=>Math.max(360,Math.round(width/1.25))
