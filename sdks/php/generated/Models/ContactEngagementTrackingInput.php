<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The Engagement tracking consent a contact upsert item carries, per Destination of the contact
*/
class ContactEngagementTrackingInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactEngagementTrackingInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactEngagementTrackingInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactEngagementTrackingInput {
        return new ContactEngagementTrackingInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the email property value. The consent of the contact's email address: the item's, else the one the contact has
     * @return EngagementTrackingObservationInput|null
    */
    public function getEmail(): ?EngagementTrackingObservationInput {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof EngagementTrackingObservationInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EngagementTrackingObservationInput::class, 'createFromDiscriminatorValue'])),
            'sms' => fn(ParseNode $n) => $o->setSms($n->getObjectValue([EngagementTrackingObservationInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the sms property value. The consent of the contact's phone on SMS: the item's, else the one the contact has
     * @return EngagementTrackingObservationInput|null
    */
    public function getSms(): ?EngagementTrackingObservationInput {
        $val = $this->getBackingStore()->get('sms');
        if (is_null($val) || $val instanceof EngagementTrackingObservationInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sms'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('sms', $this->getSms());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the email property value. The consent of the contact's email address: the item's, else the one the contact has
     * @param EngagementTrackingObservationInput|null $value Value to set for the email property.
    */
    public function setEmail(?EngagementTrackingObservationInput $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the sms property value. The consent of the contact's phone on SMS: the item's, else the one the contact has
     * @param EngagementTrackingObservationInput|null $value Value to set for the sms property.
    */
    public function setSms(?EngagementTrackingObservationInput $value): void {
        $this->getBackingStore()->set('sms', $value);
    }

}
