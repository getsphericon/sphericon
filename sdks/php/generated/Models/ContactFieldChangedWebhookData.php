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
 * The data of `contact.field_changed`
*/
class ContactFieldChangedWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactFieldChangedWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactFieldChangedWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactFieldChangedWebhookData {
        return new ContactFieldChangedWebhookData();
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
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the coreField property value. The coreField property
     * @return ContactCoreField|null
    */
    public function getCoreField(): ?ContactCoreField {
        $val = $this->getBackingStore()->get('coreField');
        if (is_null($val) || $val instanceof ContactCoreField) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'coreField'");
    }

    /**
     * Gets the customFieldKey property value. The customFieldKey property
     * @return string|null
    */
    public function getCustomFieldKey(): ?string {
        $val = $this->getBackingStore()->get('customFieldKey');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFieldKey'");
    }

    /**
     * Gets the email property value. The email property
     * @return ContactFieldChangedWebhookData_email|null
    */
    public function getEmail(): ?ContactFieldChangedWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof ContactFieldChangedWebhookData_email) {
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
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'coreField' => fn(ParseNode $n) => $o->setCoreField($n->getEnumValue(ContactCoreField::class)),
            'customFieldKey' => fn(ParseNode $n) => $o->setCustomFieldKey($n->getStringValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([ContactFieldChangedWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'fieldKind' => fn(ParseNode $n) => $o->setFieldKind($n->getEnumValue(ContactEventFieldKind::class)),
            'newValue' => fn(ParseNode $n) => $o->setNewValue($n->getObjectValue([ContactFieldChangedWebhookData_newValue::class, 'createFromDiscriminatorValue'])),
            'operation' => fn(ParseNode $n) => $o->setOperation($n->getEnumValue(ContactFieldOperation::class)),
        ];
    }

    /**
     * Gets the fieldKind property value. The fieldKind property
     * @return ContactEventFieldKind|null
    */
    public function getFieldKind(): ?ContactEventFieldKind {
        $val = $this->getBackingStore()->get('fieldKind');
        if (is_null($val) || $val instanceof ContactEventFieldKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fieldKind'");
    }

    /**
     * Gets the newValue property value. The new typed value of a set operation. Omitted for a clear.
     * @return ContactFieldChangedWebhookData_newValue|null
    */
    public function getNewValue(): ?ContactFieldChangedWebhookData_newValue {
        $val = $this->getBackingStore()->get('newValue');
        if (is_null($val) || $val instanceof ContactFieldChangedWebhookData_newValue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'newValue'");
    }

    /**
     * Gets the operation property value. The operation property
     * @return ContactFieldOperation|null
    */
    public function getOperation(): ?ContactFieldOperation {
        $val = $this->getBackingStore()->get('operation');
        if (is_null($val) || $val instanceof ContactFieldOperation) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operation'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeEnumValue('coreField', $this->getCoreField());
        $writer->writeStringValue('customFieldKey', $this->getCustomFieldKey());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeEnumValue('fieldKind', $this->getFieldKind());
        $writer->writeObjectValue('newValue', $this->getNewValue());
        $writer->writeEnumValue('operation', $this->getOperation());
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
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the coreField property value. The coreField property
     * @param ContactCoreField|null $value Value to set for the coreField property.
    */
    public function setCoreField(?ContactCoreField $value): void {
        $this->getBackingStore()->set('coreField', $value);
    }

    /**
     * Sets the customFieldKey property value. The customFieldKey property
     * @param string|null $value Value to set for the customFieldKey property.
    */
    public function setCustomFieldKey(?string $value): void {
        $this->getBackingStore()->set('customFieldKey', $value);
    }

    /**
     * Sets the email property value. The email property
     * @param ContactFieldChangedWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?ContactFieldChangedWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the fieldKind property value. The fieldKind property
     * @param ContactEventFieldKind|null $value Value to set for the fieldKind property.
    */
    public function setFieldKind(?ContactEventFieldKind $value): void {
        $this->getBackingStore()->set('fieldKind', $value);
    }

    /**
     * Sets the newValue property value. The new typed value of a set operation. Omitted for a clear.
     * @param ContactFieldChangedWebhookData_newValue|null $value Value to set for the newValue property.
    */
    public function setNewValue(?ContactFieldChangedWebhookData_newValue $value): void {
        $this->getBackingStore()->set('newValue', $value);
    }

    /**
     * Sets the operation property value. The operation property
     * @param ContactFieldOperation|null $value Value to set for the operation property.
    */
    public function setOperation(?ContactFieldOperation $value): void {
        $this->getBackingStore()->set('operation', $value);
    }

}
