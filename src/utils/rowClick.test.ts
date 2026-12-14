import { expect, test } from 'vitest'

import { isRowClick } from './rowClick.ts'

// A table row with a plain cell and a button, and a menu item rendered outside it, as a portal
// renders a row's menu in the app.
function table() {
  const root = document.createElement('div')
  root.innerHTML = `
    <label id="host">
      <table><tbody><tr id="row">
        <td id="cell"><span id="text">Ada</span></td>
        <td><button id="button"><span id="icon">x</span></button></td>
      </tr></tbody></table>
    </label>
    <div role="menu"><div role="menuitem" id="item"><span id="label">Delete</span></div></div>
  `
  const byId = (id: string) => root.querySelector(`#${id}`)
  const row = byId('row')
  if (row === null) {
    throw new Error('no row')
  }
  // The element of an id, which the table above holds.
  const element = (id: string) => {
    const found = byId(id)
    if (found === null) {
      throw new Error(`no #${id}`)
    }
    return found
  }
  return { root, row, byId, element }
}

test('a click on a cell opens the row', () => {
  const { row, byId } = table()
  expect(isRowClick(row, byId('text'))).toBe(true)
})

test('a click on a control in the row belongs to the control', () => {
  const { row, byId } = table()
  expect(isRowClick(row, byId('icon'))).toBe(false)
})

test('a click in a menu the row opened outside it does not open the row', () => {
  const { row, byId } = table()
  expect(isRowClick(row, byId('label'))).toBe(false)
})

test('a control around the table does not keep its rows from opening', () => {
  const { row, byId } = table()
  expect(isRowClick(row, byId('cell'))).toBe(true)
})

test('a click that ends a selection of the row text does not open the row', () => {
  const { root, row, element } = table()
  const text = element('text')
  document.body.append(root)
  window.getSelection()?.selectAllChildren(text)

  expect(isRowClick(row, text)).toBe(false)
})
