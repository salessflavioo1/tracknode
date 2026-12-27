import { expect, it } from 'vitest'
import { fit, MAX_FILE, rejection } from './shrink'

it.each([
  [4000, 3000, 1600, 1200],
  [3000, 4000, 1200, 1600],
  [800, 600, 800, 600],
  [20000, 1, 1600, 1],
])('%i x %i cabe em %i x %i', (w, h, width, height) => expect(fit(w, h)).toEqual({ width, height }))

it('recusa outro formato e arquivo acima de 5 MB', () => {
  expect(rejection({ type: 'image/jpeg', size: MAX_FILE })).toBeNull()
  expect(rejection({ type: 'image/png', size: MAX_FILE + 1 })).toMatch(/5 MB/)
  expect(rejection({ type: 'image/heic', size: 1 })).toMatch(/JPG ou PNG/)
})
