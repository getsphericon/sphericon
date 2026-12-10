<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
*/
class RecordEngagementTrackingInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RecordEngagementTrackingInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RecordEngagementTrackingInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RecordEngagementTrackingInput {
        return new RecordEngagementTrackingInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the consent is for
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
     * Gets the destination property value. The Destination that consented or refused: an email address on `email`, a phone number with its country code on `sms`, the Telegram user id a chat's Binding names on `telegram`
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EngagementTrackingChannel::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(EngagementTrackingState::class)),
        ];
    }

    /**
     * Gets the occurredAt property value. When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
     * @return Timestamp|null
    */
    public function getOccurredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the state property value. Whether the person agreed to have their opens and clicks tracked, or refused
     * @return EngagementTrackingState|null
    */
    public function getState(): ?EngagementTrackingState {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof EngagementTrackingState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeObjectValue('occurredAt', $this->getOccurredAt());
        $writer->writeEnumValue('state', $this->getState());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the consent is for
     * @param EngagementTrackingChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?EngagementTrackingChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the destination property value. The Destination that consented or refused: an email address on `email`, a phone number with its country code on `sms`, the Telegram user id a chat's Binding names on `telegram`
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the occurredAt property value. When the person gave or refused the consent; now when omitted. A grant may not be in the future; a refusal dated in the future is taken as now
     * @param Timestamp|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the state property value. Whether the person agreed to have their opens and clicks tracked, or refused
     * @param EngagementTrackingState|null $value Value to set for the state property.
    */
    public function setState(?EngagementTrackingState $value): void {
        $this->getBackingStore()->set('state', $value);
    }

}
