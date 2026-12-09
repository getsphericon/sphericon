<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of the Contact's Engagement tracking consent on one Channel (ADR 0120), read live asrecorded, whatever the Workspace's default: on email the consent of its email address, on sms ofits phone, on telegram of its own chats, which read `denied` when any is denied, `granted` when ithas one and all are granted, and as none recorded otherwise. A Contact without a Destination onthe Channel has none recorded.
*/
class EngagementTrackingLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingLeafInput {
        return new EngagementTrackingLeafInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel whose consent is tested
     * @return EngagementTrackingChannel|null
    */
    public function getChannel(): ?EngagementTrackingChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof EngagementTrackingChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EngagementTrackingChannel::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(EngagementTrackingLeafInput_kind::class)),
            'test' => fn(ParseNode $n) => $o->setTest($n->getObjectValue([EngagementTrackingTestInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return EngagementTrackingLeafInput_kind|null
    */
    public function getKind(): ?EngagementTrackingLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof EngagementTrackingLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the test property value. What it asks of the consent
     * @return EngagementTrackingTestInput|null
    */
    public function getTest(): ?EngagementTrackingTestInput {
        $val = $this->getBackingStore()->get('test');
        if (is_null($val) || $val instanceof EngagementTrackingTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'test'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('test', $this->getTest());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel whose consent is tested
     * @param EngagementTrackingChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?EngagementTrackingChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param EngagementTrackingLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?EngagementTrackingLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the test property value. What it asks of the consent
     * @param EngagementTrackingTestInput|null $value Value to set for the test property.
    */
    public function setTest(?EngagementTrackingTestInput $value): void {
        $this->getBackingStore()->set('test', $value);
    }

}
