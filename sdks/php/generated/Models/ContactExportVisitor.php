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
 * An anonymous device (visitor) bound to the contact
*/
class ContactExportVisitor implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportVisitor and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportVisitor
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportVisitor {
        return new ContactExportVisitor();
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
     * Gets the namespace property value. Whose id it is: the tracker's or a customer data platform's
     * @return ContactExportVisitorNamespace|null
    */
    public function getEscapedNamespace(): ?ContactExportVisitorNamespace {
        $val = $this->getBackingStore()->get('escapedNamespace');
        if (is_null($val) || $val instanceof ContactExportVisitorNamespace) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'escapedNamespace'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'namespace' => fn(ParseNode $n) => $o->setEscapedNamespace($n->getEnumValue(ContactExportVisitorNamespace::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'lastSeenAt' => fn(ParseNode $n) => $o->setLastSeenAt($n->getDateTimeValue()),
            'visitorId' => fn(ParseNode $n) => $o->setVisitorId($n->getStringValue()),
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
     * Gets the lastSeenAt property value. When the visitor was last seen
     * @return DateTime|null
    */
    public function getLastSeenAt(): ?DateTime {
        $val = $this->getBackingStore()->get('lastSeenAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastSeenAt'");
    }

    /**
     * Gets the visitorId property value. The visitor id the tracker or the platform assigned
     * @return string|null
    */
    public function getVisitorId(): ?string {
        $val = $this->getBackingStore()->get('visitorId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeEnumValue('namespace', $this->getEscapedNamespace());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeDateTimeValue('lastSeenAt', $this->getLastSeenAt());
        $writer->writeStringValue('visitorId', $this->getVisitorId());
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
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the namespace property value. Whose id it is: the tracker's or a customer data platform's
     * @param ContactExportVisitorNamespace|null $value Value to set for the namespace property.
    */
    public function setEscapedNamespace(?ContactExportVisitorNamespace $value): void {
        $this->getBackingStore()->set('escapedNamespace', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the lastSeenAt property value. When the visitor was last seen
     * @param DateTime|null $value Value to set for the lastSeenAt property.
    */
    public function setLastSeenAt(?DateTime $value): void {
        $this->getBackingStore()->set('lastSeenAt', $value);
    }

    /**
     * Sets the visitorId property value. The visitor id the tracker or the platform assigned
     * @param string|null $value Value to set for the visitorId property.
    */
    public function setVisitorId(?string $value): void {
        $this->getBackingStore()->set('visitorId', $value);
    }

}
