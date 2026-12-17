<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * An event tracked for the contact or its visitors
*/
class ContactExportEvent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportEvent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportEvent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportEvent {
        return new ContactExportEvent();
    }

    /**
     * Gets the action property value. Event action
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
     * Gets the backfill property value. Whether the event was loaded as history rather than tracked live
     * @return bool|null
    */
    public function getBackfill(): ?bool {
        $val = $this->getBackingStore()->get('backfill');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'backfill'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the email property value. Email address associated with the event
     * @return ContactExportEvent_email|null
    */
    public function getEmail(): ?ContactExportEvent_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof ContactExportEvent_email) {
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
            'backfill' => fn(ParseNode $n) => $o->setBackfill($n->getBooleanValue()),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([ContactExportEvent_email::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getDateTimeValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([ContactExportEvent_phone::class, 'createFromDiscriminatorValue'])),
            'properties' => fn(ParseNode $n) => $o->setProperties($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'sourceId' => fn(ParseNode $n) => $o->setSourceId($n->getObjectValue([ContactExportEvent_sourceId::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
            'visitorId' => fn(ParseNode $n) => $o->setVisitorId($n->getObjectValue([ContactExportEvent_visitorId::class, 'createFromDiscriminatorValue'])),
            'visitorNamespace' => fn(ParseNode $n) => $o->setVisitorNamespace($n->getObjectValue([ContactExportEvent_visitorNamespace::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the occurredAt property value. When the event happened: the time the source gave, or when it was published if it gave none
     * @return DateTime|null
    */
    public function getOccurredAt(): ?DateTime {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the phone property value. Phone number associated with the event
     * @return ContactExportEvent_phone|null
    */
    public function getPhone(): ?ContactExportEvent_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof ContactExportEvent_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the properties property value. Event properties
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
     * Gets the sourceId property value. Source identifier
     * @return ContactExportEvent_sourceId|null
    */
    public function getSourceId(): ?ContactExportEvent_sourceId {
        $val = $this->getBackingStore()->get('sourceId');
        if (is_null($val) || $val instanceof ContactExportEvent_sourceId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sourceId'");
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
     * Gets the visitorId property value. Visitor id the event was tracked under
     * @return ContactExportEvent_visitorId|null
    */
    public function getVisitorId(): ?ContactExportEvent_visitorId {
        $val = $this->getBackingStore()->get('visitorId');
        if (is_null($val) || $val instanceof ContactExportEvent_visitorId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorId'");
    }

    /**
     * Gets the visitorNamespace property value. The namespace of that visitor id; null when the event has no visitor
     * @return ContactExportEvent_visitorNamespace|null
    */
    public function getVisitorNamespace(): ?ContactExportEvent_visitorNamespace {
        $val = $this->getBackingStore()->get('visitorNamespace');
        if (is_null($val) || $val instanceof ContactExportEvent_visitorNamespace) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorNamespace'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('action', $this->getAction());
        $writer->writeBooleanValue('backfill', $this->getBackfill());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeDateTimeValue('occurredAt', $this->getOccurredAt());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeObjectValue('properties', $this->getProperties());
        $writer->writeObjectValue('sourceId', $this->getSourceId());
        $writer->writeStringValue('subjectId', $this->getSubjectId());
        $writer->writeObjectValue('visitorId', $this->getVisitorId());
        $writer->writeObjectValue('visitorNamespace', $this->getVisitorNamespace());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. Event action
     * @param string|null $value Value to set for the action property.
    */
    public function setAction(?string $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the backfill property value. Whether the event was loaded as history rather than tracked live
     * @param bool|null $value Value to set for the backfill property.
    */
    public function setBackfill(?bool $value): void {
        $this->getBackingStore()->set('backfill', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the email property value. Email address associated with the event
     * @param ContactExportEvent_email|null $value Value to set for the email property.
    */
    public function setEmail(?ContactExportEvent_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the occurredAt property value. When the event happened: the time the source gave, or when it was published if it gave none
     * @param DateTime|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?DateTime $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the phone property value. Phone number associated with the event
     * @param ContactExportEvent_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?ContactExportEvent_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the properties property value. Event properties
     * @param JsonObject|null $value Value to set for the properties property.
    */
    public function setProperties(?JsonObject $value): void {
        $this->getBackingStore()->set('properties', $value);
    }

    /**
     * Sets the sourceId property value. Source identifier
     * @param ContactExportEvent_sourceId|null $value Value to set for the sourceId property.
    */
    public function setSourceId(?ContactExportEvent_sourceId $value): void {
        $this->getBackingStore()->set('sourceId', $value);
    }

    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param string|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?string $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the visitorId property value. Visitor id the event was tracked under
     * @param ContactExportEvent_visitorId|null $value Value to set for the visitorId property.
    */
    public function setVisitorId(?ContactExportEvent_visitorId $value): void {
        $this->getBackingStore()->set('visitorId', $value);
    }

    /**
     * Sets the visitorNamespace property value. The namespace of that visitor id; null when the event has no visitor
     * @param ContactExportEvent_visitorNamespace|null $value Value to set for the visitorNamespace property.
    */
    public function setVisitorNamespace(?ContactExportEvent_visitorNamespace $value): void {
        $this->getBackingStore()->set('visitorNamespace', $value);
    }

}
