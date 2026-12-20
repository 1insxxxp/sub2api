import { afterAll, beforeAll } from 'vitest'

// jsdom exposes HTMLDialogElement but may not implement its native top-layer methods.
const prototype = HTMLDialogElement.prototype
const originalShow = Object.getOwnPropertyDescriptor(prototype, 'showModal')
const originalClose = Object.getOwnPropertyDescriptor(prototype, 'close')

beforeAll(() => {
  if (!originalShow) prototype.showModal = function () { this.open = true }
  if (!originalClose) prototype.close = function () { this.open = false }
})

afterAll(() => {
  if (!originalShow) Reflect.deleteProperty(prototype, 'showModal')
  if (!originalClose) Reflect.deleteProperty(prototype, 'close')
})
