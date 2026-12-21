import type { DocsLinkId } from '../../../utils/docs.ts'

export interface BackendSdk {
  id: 'node' | 'go' | 'java' | 'csharp' | 'python' | 'php' | 'ruby'
  label: string
  docs: DocsLinkId
  language: string
  sample: (apiUrl: string) => string
}

// Each sample sends the event of ApiEventSample through the SDK's own generated call. The names are
// those of the packages under sdks/ and packages/node, which a README of each also shows.
export const BACKEND_SDKS: BackendSdk[] = [
  {
    id: 'node',
    label: 'Node',
    docs: 'sdk-node',
    language: 'typescript',
    sample: (apiUrl) => `import { configure, eventsCreate } from '@sphericon/node'

configure({ baseUrl: '${apiUrl}', token: process.env.SPHERICON_API_TOKEN! })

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

	sphericon "github.com/getsphericon/sphericon/sdks/go"
	"github.com/getsphericon/sphericon/sdks/go/generated"
)

func main() {
	client, err := sphericon.NewClient("${apiUrl}", os.Getenv("SPHERICON_API_TOKEN"))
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
    sample: (apiUrl) => `import com.sphericon.Sphericon;
import com.sphericon.generated.models.EventInput;
import com.sphericon.generated.models.RecordEventsInput;
import java.net.URI;
import java.util.List;

var client = Sphericon.connect(URI.create("${apiUrl}"), System.getenv("SPHERICON_API_TOKEN"));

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

var client = Sphericon.Client.Connect(new Uri("${apiUrl}"),
    Environment.GetEnvironmentVariable("SPHERICON_API_TOKEN")!);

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
    async with connect("${apiUrl}", os.environ["SPHERICON_API_TOKEN"]) as client:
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

$client = Client::connect('${apiUrl}', getenv('SPHERICON_API_TOKEN'));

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

client = Sphericon.connect("${apiUrl}", ENV.fetch("SPHERICON_API_TOKEN"))

event = Sphericon::Generated::Models::EventInput.new
event.subject_id = "test-user"
event.action = "setup.test"
body = Sphericon::Generated::Models::RecordEventsInput.new
body.events = [event]
client.events.post(body).resume`,
  },
]
