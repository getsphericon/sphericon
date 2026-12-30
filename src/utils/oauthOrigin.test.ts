import { expect, test } from 'vitest'

import { oauthOrigin } from './oauthOrigin.ts'

test.each([
  {
    name: 'a Connection authorized again',
    state: '101.45.MFRGGZDFMZTWQ2LK.example-ads',
    origin: { workspaceId: '101', connectionId: '45', providerId: 'example-ads' },
  },
  {
    name: 'a new Connection',
    state: '101.0.MFRGGZDFMZTWQ2LK.example-ads',
    origin: { workspaceId: '101', connectionId: undefined, providerId: 'example-ads' },
  },
  {
    name: 'a Provider whose id holds a dot',
    state: '101.45.MFRGGZDFMZTWQ2LK.example.ads',
    origin: { workspaceId: '101', connectionId: '45', providerId: 'example.ads' },
  },
])('the state says where $name was started from', ({ state, origin }) => {
  expect(oauthOrigin(state)).toEqual(origin)
})

test.each([
  '101.attempt',
  '101.45x.MFRGGZDFMZTWQ2LK.example-ads',
  '101.45.MFRGGZDFMZTWQ2LK...',
  '101.45.MFRGGZDFMZTWQ2LK.example/../../account',
  '101.45.MFRGGZDFMZTWQ2LK.',
])('%s names the Workspace alone', (state) => {
  expect(oauthOrigin(state)).toEqual({
    workspaceId: '101',
    connectionId: undefined,
    providerId: undefined,
  })
})

test.each([null, '', 'attempt', '0.45.MFRGGZDFMZTWQ2LK.example-ads', '//example.com'])(
  '%s names no Workspace',
  (state) => {
    expect(oauthOrigin(state)).toBeUndefined()
  },
)
