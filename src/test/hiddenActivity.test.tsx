import { Activity, use } from 'react'
import { expect, test } from 'vitest'
import { render } from 'vitest-browser-react'

// React 19.3.1 throws "Cannot read properties of null (reading '_retryCache')" as an unhandled
// rejection when a hidden Activity is deleted while a child of it waits for data, once the data
// arrives. Mantine renders a hidden Activity for a closed `keepMounted` Popover or Transition, so a
// test that ended while one loaded failed the run at random. The patch of react-dom in
// pnpm-workspace.yaml backports React's fix; without it this test fails the run.

function Waiting({ data }: { data: Promise<string> }) {
  return <p>{use(data)}</p>
}

const VISIBLE = 'Visible'

function Page({ data }: { data: Promise<string> | null }) {
  return (
    <>
      <p>{VISIBLE}</p>
      {data && (
        <Activity mode="hidden">
          <Waiting data={data} />
        </Activity>
      )}
    </>
  )
}

test('a hidden Activity deleted while its data loads stays quiet when the data arrives', async () => {
  const { promise: data, resolve: arrive } = Promise.withResolvers<string>()

  const screen = await render(<Page data={data} />)
  await screen.rerender(<Page data={null} />)
  arrive('Hidden')
  await data

  await expect.element(screen.getByText(VISIBLE)).toBeVisible()
})
