<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The data of a customer's own Event, whose `type` is its action
*/
class CustomerEventWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomerEventWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomerEventWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomerEventWebhookData {
        return new CustomerEventWebhookData();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the contactId property value. The Contact the Event resolved to; null for an anonymous Event
     * @return EntityId|null
    */
    public function getContactId(): ?EntityId {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the email property value. The email property
     * @return CustomerEventWebhookData_email|null
    */
    public function getEmail(): ?CustomerEventWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof CustomerEventWebhookData_email) {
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
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([CustomerEventWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([CustomerEventWebhookData_phone::class, 'createFromDiscriminatorValue'])),
            'properties' => fn(ParseNode $n) => $o->setProperties($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getObjectValue([CustomerEventWebhookData_subjectId::class, 'createFromDiscriminatorValue'])),
            'visitorId' => fn(ParseNode $n) => $o->setVisitorId($n->getObjectValue([CustomerEventWebhookData_visitorId::class, 'createFromDiscriminatorValue'])),
            'visitorNamespace' => fn(ParseNode $n) => $o->setVisitorNamespace($n->getObjectValue([CustomerEventWebhookData_visitorNamespace::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the phone property value. The phone property
     * @return CustomerEventWebhookData_phone|null
    */
    public function getPhone(): ?CustomerEventWebhookData_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof CustomerEventWebhookData_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the properties property value. The Event's properties, as they were sent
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
     * Gets the subjectId property value. The subject id the Event named
     * @return CustomerEventWebhookData_subjectId|null
    */
    public function getSubjectId(): ?CustomerEventWebhookData_subjectId {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || $val instanceof CustomerEventWebhookData_subjectId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Gets the visitorId property value. The anonymous device the Event came from
     * @return CustomerEventWebhookData_visitorId|null
    */
    public function getVisitorId(): ?CustomerEventWebhookData_visitorId {
        $val = $this->getBackingStore()->get('visitorId');
        if (is_null($val) || $val instanceof CustomerEventWebhookData_visitorId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorId'");
    }

    /**
     * Gets the visitorNamespace property value. The namespace of that visitor id; null when the Event has no visitor
     * @return CustomerEventWebhookData_visitorNamespace|null
    */
    public function getVisitorNamespace(): ?CustomerEventWebhookData_visitorNamespace {
        $val = $this->getBackingStore()->get('visitorNamespace');
        if (is_null($val) || $val instanceof CustomerEventWebhookData_visitorNamespace) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorNamespace'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeObjectValue('properties', $this->getProperties());
        $writer->writeObjectValue('subjectId', $this->getSubjectId());
        $writer->writeObjectValue('visitorId', $this->getVisitorId());
        $writer->writeObjectValue('visitorNamespace', $this->getVisitorNamespace());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the contactId property value. The Contact the Event resolved to; null for an anonymous Event
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the email property value. The email property
     * @param CustomerEventWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?CustomerEventWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the phone property value. The phone property
     * @param CustomerEventWebhookData_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?CustomerEventWebhookData_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the properties property value. The Event's properties, as they were sent
     * @param JsonObject|null $value Value to set for the properties property.
    */
    public function setProperties(?JsonObject $value): void {
        $this->getBackingStore()->set('properties', $value);
    }

    /**
     * Sets the subjectId property value. The subject id the Event named
     * @param CustomerEventWebhookData_subjectId|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?CustomerEventWebhookData_subjectId $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the visitorId property value. The anonymous device the Event came from
     * @param CustomerEventWebhookData_visitorId|null $value Value to set for the visitorId property.
    */
    public function setVisitorId(?CustomerEventWebhookData_visitorId $value): void {
        $this->getBackingStore()->set('visitorId', $value);
    }

    /**
     * Sets the visitorNamespace property value. The namespace of that visitor id; null when the Event has no visitor
     * @param CustomerEventWebhookData_visitorNamespace|null $value Value to set for the visitorNamespace property.
    */
    public function setVisitorNamespace(?CustomerEventWebhookData_visitorNamespace $value): void {
        $this->getBackingStore()->set('visitorNamespace', $value);
    }

}
