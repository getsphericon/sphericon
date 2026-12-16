<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for creating an email broadcast: an omitted field takes its default
*/
class CreateEmailBroadcastInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateEmailBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateEmailBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateEmailBroadcastInput {
        return new CreateEmailBroadcastInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the broadcast sends on: `content` is email's
     * @return CreateEmailBroadcastInput_channel|null
    */
    public function getChannel(): ?CreateEmailBroadcastInput_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof CreateEmailBroadcastInput_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the content property value. What the broadcast says; omitted is an empty subject and body from the integration's default sender
     * @return EmailBroadcastContentInput|null
    */
    public function getContent(): ?EmailBroadcastContentInput {
        $val = $this->getBackingStore()->get('content');
        if (is_null($val) || $val instanceof EmailBroadcastContentInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'content'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(CreateEmailBroadcastInput_channel::class)),
            'content' => fn(ParseNode $n) => $o->setContent($n->getObjectValue([EmailBroadcastContentInput::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'segmentId' => fn(ParseNode $n) => $o->setSegmentId($n->getStringValue()),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the integrationId property value. Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400.
     * @return EntityId|null
    */
    public function getIntegrationId(): ?EntityId {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the name property value. Internal broadcast name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the segmentId property value. The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400.
     * @return string|null
    */
    public function getSegmentId(): ?string {
        $val = $this->getBackingStore()->get('segmentId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentId'");
    }

    /**
     * Gets the topicId property value. The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400.
     * @return EntityId|null
    */
    public function getTopicId(): ?EntityId {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('content', $this->getContent());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeStringValue('segmentId', $this->getSegmentId());
        $writer->writeObjectValue('topicId', $this->getTopicId());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the broadcast sends on: `content` is email's
     * @param CreateEmailBroadcastInput_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?CreateEmailBroadcastInput_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the content property value. What the broadcast says; omitted is an empty subject and body from the integration's default sender
     * @param EmailBroadcastContentInput|null $value Value to set for the content property.
    */
    public function setContent(?EmailBroadcastContentInput $value): void {
        $this->getBackingStore()->set('content', $value);
    }

    /**
     * Sets the integrationId property value. Sending integration, of the broadcast's Channel; null or omitted means the Channel's default. An archived integration, or one of another Channel, is refused with 400.
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the name property value. Internal broadcast name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the segmentId property value. The segment the broadcast goes to; all contacts is a segment whose condition is empty. Omitted leaves the audience to be chosen later (ADR 0202): Send and Schedule refuse the draft with 400 until an update or a change of its segment names one. An archived segment is refused with 400.
     * @param string|null $value Value to set for the segmentId property.
    */
    public function setSegmentId(?string $value): void {
        $this->getBackingStore()->set('segmentId', $value);
    }

    /**
     * Sets the topicId property value. The topic the broadcast belongs to (ADR 0276): an opt-out of it stops the broadcast's email, and its unsubscribe link leaves the topic. Null or omitted is none. An unknown or archived topic is refused with 400.
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

}
