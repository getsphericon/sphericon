<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for previewing a condition's segment
*/
class PreviewSegmentInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PreviewSegmentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PreviewSegmentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PreviewSegmentInput {
        return new PreviewSegmentInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result alsocounts the recipients the Broadcast would take now.
     * @return BroadcastChannel|null
    */
    public function getChannel(): ?BroadcastChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof BroadcastChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the condition property value. Condition; absent means all contacts
     * @return SegmentConditionInput|null
    */
    public function getCondition(): ?SegmentConditionInput {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof SegmentConditionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'condition'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(BroadcastChannel::class)),
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([SegmentConditionInput::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the integrationId property value. The Integration the Broadcast routes through; null or absent is the Channel's default. Only read with a channel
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
     * Gets the topicId property value. The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on emailand Telegram the recipients leave out the contacts who left the Topic, as the Broadcast's ownaudience does, and SMS is Channel-wide, so the Topic changes nothing there.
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
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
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
     * Sets the channel property value. The Channel of a Broadcast the audience is asked for (ADR 0149). When given, the result alsocounts the recipients the Broadcast would take now.
     * @param BroadcastChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?BroadcastChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the condition property value. Condition; absent means all contacts
     * @param SegmentConditionInput|null $value Value to set for the condition property.
    */
    public function setCondition(?SegmentConditionInput $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the integrationId property value. The Integration the Broadcast routes through; null or absent is the Channel's default. Only read with a channel
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the topicId property value. The Topic of the Broadcast (ADR 0276); null or absent is none. Only read with a channel: on emailand Telegram the recipients leave out the contacts who left the Topic, as the Broadcast's ownaudience does, and SMS is Channel-wide, so the Topic changes nothing there.
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

}
