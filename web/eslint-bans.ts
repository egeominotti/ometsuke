// What no file of the console may write: event text is data, so it is never parsed as markup.
// `no-restricted-syntax` takes these; scripts/eslint-bans.test.ts proves each one fires.
const MARKUP = 'Event text is data: render it as text'

export const BANS: { selector: string; message: string }[] = [
  { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: MARKUP },
  // The same prop spread from an object: `<div {...{ dangerouslySetInnerHTML: x }} />`, `createElement('div', { dangerouslySetInnerHTML })`.
  { selector: "Property[key.name='dangerouslySetInnerHTML']", message: MARKUP },
  { selector: "Property[key.value='dangerouslySetInnerHTML']", message: MARKUP },
  { selector: "AssignmentExpression[left.property.name=/^(innerHTML|outerHTML)$/]", message: MARKUP },
  { selector: "CallExpression[callee.property.name='insertAdjacentHTML']", message: MARKUP },
]
