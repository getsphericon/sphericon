import type { DocsLinkId } from '../../../utils/docs.ts'

export interface BackendSdk {
  id: 'node' | 'go' | 'java' | 'csharp' | 'python' | 'php' | 'ruby'
  label: string
  docs: DocsLinkId
  language: string
  // apiUrl is the address of an instance the SDK does not call by itself.
  sample: (apiUrl?: string) => string
}

// The address every SDK calls when it is given none: the contract's production server.
const SDK_DEFAULT_API_URL = 'https://api.sphericon.app'

// sdkSample is the SDK's sample for the instance whose API answers at apiUrl.
export function sdkSample(sdk: BackendSdk, apiUrl: string) {
  return sdk.sample(apiUrl === SDK_DEFAULT_API_URL ? undefined : apiUrl)
}

// Each sample sends the event of ApiEventSample through the SDK's own generated call. The names are
// those of each SDK's package, which the README of its repository also shows (sdks/README.md).
export const BACKEND_SDKS: BackendSdk[] = [
  {
    id: 'node',
    label: 'Node',
    docs: 'sdk-node',
    language: 'typescript',
    sample: (apiUrl) => `import { configure, eventsCreate } from '@sphericon/node'

configure({ token: process.env.SPHERICON_API_TOKEN!${apiUrl ? `, baseUrl: '${apiUrl}'` : ''} })

const { status } = await eventsCreate({
  events: [{ subjectId: 'test-user', action: 'setup.test' }],
})
if (status >= 400) {
  throw new Error('Event creation failed with status ' + status)
}`,
  },
  {
    id: 'go',
    label: 'Go',
    docs: 'sdk-go',
    language: 'go',
    sample: (apiUrl) => `package main

import (
	"context"
	"log"
	"os"

	sphericon "github.com/getsphericon/sphericon-sdk-go"
	"github.com/getsphericon/sphericon-sdk-go/generated"
)

func main() {
	client, err := sphericon.NewClient(os.Getenv("SPHERICON_API_TOKEN")${apiUrl ? `, sphericon.WithBaseURL("${apiUrl}")` : ''})
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.EventsCreate(context.Background(), &generated.RecordEventsInput{
		Events: []generated.EventInput{{SubjectId: "test-user", Action: "setup.test"}},
	}, generated.EventsCreateParams{})
	if err != nil {
		log.Fatal(err)
	}
}`,
  },
  {
    id: 'java',
    label: 'Java',
    docs: 'sdk-java',
    language: 'java',
    sample: (apiUrl) => `import com.getsphericon.Sphericon;
import com.getsphericon.generated.models.EventInput;
import com.getsphericon.generated.models.RecordEventsInput;
${apiUrl ? 'import java.net.URI;\n' : ''}import java.util.List;

var client = Sphericon.connect(System.getenv("SPHERICON_API_TOKEN")${apiUrl ? `, URI.create("${apiUrl}")` : ''});

var event = new EventInput();
event.setSubjectId("test-user");
event.setAction("setup.test");
var body = new RecordEventsInput();
body.setEvents(List.of(event));
client.events().post(body);`,
  },
  {
    id: 'csharp',
    label: 'C#',
    docs: 'sdk-csharp',
    language: 'csharp',
    sample: (apiUrl) => `using System.Collections.Generic;
using Sphericon.Generated.Models;

var client = Sphericon.Client.Connect(
    Environment.GetEnvironmentVariable("SPHERICON_API_TOKEN")!${apiUrl ? `,\n    new Uri("${apiUrl}")` : ''});

await client.Events.PostAsync(new RecordEventsInput
{
    Events = new List<EventInput>
    {
        new EventInput { SubjectId = "test-user", Action = "setup.test" },
    },
});`,
  },
  {
    id: 'python',
    label: 'Python',
    docs: 'sdk-python',
    language: 'python',
    sample: (apiUrl) => `import asyncio
import os

from sphericon import connect
from sphericon.generated.models.event_input import EventInput
from sphericon.generated.models.record_events_input import RecordEventsInput

async def main():
    async with connect(os.environ["SPHERICON_API_TOKEN"]${apiUrl ? `, api_url="${apiUrl}"` : ''}) as client:
        await client.events.post(
            RecordEventsInput(events=[EventInput(subject_id="test-user", action="setup.test")])
        )

asyncio.run(main())`,
  },
  {
    id: 'php',
    label: 'PHP',
    docs: 'sdk-php',
    language: 'php',
    sample: (apiUrl) => `use Sphericon\\Client;
use Sphericon\\Generated\\Models\\EventInput;
use Sphericon\\Generated\\Models\\RecordEventsInput;

$client = Client::connect(getenv('SPHERICON_API_TOKEN')${apiUrl ? `, '${apiUrl}'` : ''});

$event = new EventInput();
$event->setSubjectId('test-user');
$event->setAction('setup.test');
$body = new RecordEventsInput();
$body->setEvents([$event]);
$client->api->events()->post($body)->wait();`,
  },
  {
    id: 'ruby',
    label: 'Ruby',
    docs: 'sdk-ruby',
    language: 'ruby',
    sample: (apiUrl) => `require "sphericon"

client = Sphericon.connect(ENV.fetch("SPHERICON_API_TOKEN")${apiUrl ? `, api_url: "${apiUrl}"` : ''})

event = Sphericon::Generated::Models::EventInput.new
event.subject_id = "test-user"
event.action = "setup.test"
body = Sphericon::Generated::Models::RecordEventsInput.new
body.events = [event]
client.events.post(body).resume`,
  },
]
