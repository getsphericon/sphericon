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
     * Gets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with arefund_id also matches that refund within its order, even without a clientEventId. An order is cancelledonce: a further Order Cancelled of it is a repeat, whatever its time. A repeatedfinancial identity must agree on the Order, action, amount, currency, any refund_id and,when both send a products list, the products (a repeat without products agrees with any).An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @return ClientEventId|null
    */
    public function getClientEventId(): ?ClientEventId {
        $val = $this->getBackingStore()->get('clientEventId');
        if (is_null($val) || $val instanceof ClientEventId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clientEventId'");
    }

    /**
     * Gets the email property value. Email address associated with the event
     * @return EmailAddress|null
    */
    public function getEmail(): ?EmailAddress {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof EmailAddress) {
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
            'clientEventId' => fn(ParseNode $n) => $o->setClientEventId($n->getObjectValue([ClientEventId::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([EventInput_phone::class, 'createFromDiscriminatorValue'])),
            'properties' => fn(ParseNode $n) => $o->setProperties($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
        ];
    }

    /**
     * Gets the occurredAt property value. Event occurrence timestamp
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
     * Gets the phone property value. Phone number associated with the event
     * @return EventInput_phone|null
    */
    public function getPhone(): ?EventInput_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof EventInput_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the properties property value. Event properties. Supply both `order_system` and `order_store` as stable external textidentifiers on order events when the Workspace receives orders from several stores.Forwarded copies of the same order must use the same identifiers. The Workspace'sauthoritative feed, when set for that origin, determines which copies are recorded.
     * @return JsonObject|null
    */
    public function getProperties(): ?JsonObject {
        $val = $this->getBackingStore()->get('properties');
        if (is_null($val) || $val instanceof JsonObject) {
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
        $writer->writeObjectValue('clientEventId', $this->getClientEventId());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('occurredAt', $this->getOccurredAt());
        $writer->writeObjectValue('phone', $this->getPhone());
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
     * Sets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with arefund_id also matches that refund within its order, even without a clientEventId. An order is cancelledonce: a further Order Cancelled of it is a repeat, whatever its time. A repeatedfinancial identity must agree on the Order, action, amount, currency, any refund_id and,when both send a products list, the products (a repeat without products agrees with any).An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @param ClientEventId|null $value Value to set for the clientEventId property.
    */
    public function setClientEventId(?ClientEventId $value): void {
        $this->getBackingStore()->set('clientEventId', $value);
    }

    /**
     * Sets the email property value. Email address associated with the event
     * @param EmailAddress|null $value Value to set for the email property.
    */
    public function setEmail(?EmailAddress $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the occurredAt property value. Event occurrence timestamp
     * @param Timestamp|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the phone property value. Phone number associated with the event
     * @param EventInput_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?EventInput_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the properties property value. Event properties. Supply both `order_system` and `order_store` as stable external textidentifiers on order events when the Workspace receives orders from several stores.Forwarded copies of the same order must use the same identifiers. The Workspace'sauthoritative feed, when set for that origin, determines which copies are recorded.
     * @param JsonObject|null $value Value to set for the properties property.
    */
    public function setProperties(?JsonObject $value): void {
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
