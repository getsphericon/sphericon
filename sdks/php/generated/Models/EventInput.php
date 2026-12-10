<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Event payload
*/
class EventInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventInput {
        return new EventInput();
    }

    /**
     * Gets the action property value. Customer Event action. System events and Instance activity actions are reserved.
     * @return string|null
    */
    public function getAction(): ?string {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by order_id, and an Order Refunded with arefund_id matches by order_id and refund_id, even without a clientEventId. A repeatedfinancial identity must agree on the Order, action, amount, currency and any refund_id.An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @return string|null
    */
    public function getClientEventId(): ?string {
        $val = $this->getBackingStore()->get('clientEventId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clientEventId'");
    }

    /**
     * Gets the email property value. Email address associated with the event
     * @return string|null
    */
    public function getEmail(): ?string {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_string($val)) {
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
            'action' => fn(ParseNode $n) => $o->setAction($n->getStringValue()),
            'clientEventId' => fn(ParseNode $n) => $o->setClientEventId($n->getStringValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getStringValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getStringValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getStringValue()),
            'properties' => fn(ParseNode $n) => $o->setProperties($n->getObjectValue([EventInput_properties::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
        ];
    }

    /**
     * Gets the occurredAt property value. Event occurrence timestamp
     * @return string|null
    */
    public function getOccurredAt(): ?string {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the phone property value. Phone number associated with the event
     * @return string|null
    */
    public function getPhone(): ?string {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the properties property value. Event properties
     * @return EventInput_properties|null
    */
    public function getProperties(): ?EventInput_properties {
        $val = $this->getBackingStore()->get('properties');
        if (is_null($val) || $val instanceof EventInput_properties) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'properties'");
    }

    /**
     * Gets the subjectId property value. Canonical subject identifier
     * @return string|null
    */
    public function getSubjectId(): ?string {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('action', $this->getAction());
        $writer->writeStringValue('clientEventId', $this->getClientEventId());
        $writer->writeStringValue('email', $this->getEmail());
        $writer->writeStringValue('occurredAt', $this->getOccurredAt());
        $writer->writeStringValue('phone', $this->getPhone());
        $writer->writeObjectValue('properties', $this->getProperties());
        $writer->writeStringValue('subjectId', $this->getSubjectId());
    }

    /**
     * Sets the action property value. Customer Event action. System events and Instance activity actions are reserved.
     * @param string|null $value Value to set for the action property.
    */
    public function setAction(?string $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by order_id, and an Order Refunded with arefund_id matches by order_id and refund_id, even without a clientEventId. A repeatedfinancial identity must agree on the Order, action, amount, currency and any refund_id.An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @param string|null $value Value to set for the clientEventId property.
    */
    public function setClientEventId(?string $value): void {
        $this->getBackingStore()->set('clientEventId', $value);
    }

    /**
     * Sets the email property value. Email address associated with the event
     * @param string|null $value Value to set for the email property.
    */
    public function setEmail(?string $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the occurredAt property value. Event occurrence timestamp
     * @param string|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?string $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the phone property value. Phone number associated with the event
     * @param string|null $value Value to set for the phone property.
    */
    public function setPhone(?string $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the properties property value. Event properties
     * @param EventInput_properties|null $value Value to set for the properties property.
    */
    public function setProperties(?EventInput_properties $value): void {
        $this->getBackingStore()->set('properties', $value);
    }

    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param string|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?string $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

}
