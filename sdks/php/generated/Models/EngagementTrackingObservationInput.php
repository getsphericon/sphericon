<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One Engagement tracking observation of a contact's Destination
*/
class EngagementTrackingObservationInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingObservationInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingObservationInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingObservationInput {
        return new EngagementTrackingObservationInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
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
