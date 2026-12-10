<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Per-item result of a contacts batch, in request order
*/
class ContactBatchItemResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactBatchItemResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactBatchItemResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactBatchItemResult {
        return new ContactBatchItemResult();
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
     * Gets the contactId property value. The contact the item resolved to; absent when failed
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
     * Gets the error property value. Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
     * @return ProblemDetails|null
    */
    public function getError(): ?ProblemDetails {
        $val = $this->getBackingStore()->get('error');
        if (is_null($val) || $val instanceof ProblemDetails) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'error'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'error' => fn(ParseNode $n) => $o->setError($n->getObjectValue([ProblemDetails::class, 'createFromDiscriminatorValue'])),
            'index' => fn(ParseNode $n) => $o->setIndex($n->getIntegerValue()),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getEnumValue(ContactBatchStatus::class)),
            'warnings' => fn(ParseNode $n) => $o->setWarnings($n->getCollectionOfEnumValues(ContactBatchWarning::class)),
        ];
    }

    /**
     * Gets the index property value. Zero-based position of the item in the request
     * @return int|null
    */
    public function getIndex(): ?int {
        $val = $this->getBackingStore()->get('index');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'index'");
    }

    /**
     * Gets the status property value. created or updated on success; failed when the item was rejected
     * @return ContactBatchStatus|null
    */
    public function getStatus(): ?ContactBatchStatus {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || $val instanceof ContactBatchStatus) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Gets the warnings property value. Traits of the item worth a look; absent when there are none or the item failed
     * @return array<ContactBatchWarning>|null
    */
    public function getWarnings(): ?array {
        $val = $this->getBackingStore()->get('warnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactBatchWarning::class);
            /** @var array<ContactBatchWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'warnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeObjectValue('error', $this->getError());
        $writer->writeIntegerValue('index', $this->getIndex());
        $writer->writeEnumValue('status', $this->getStatus());
        $writer->writeCollectionOfEnumValues('warnings', $this->getWarnings());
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
     * Sets the contactId property value. The contact the item resolved to; absent when failed
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the error property value. Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
     * @param ProblemDetails|null $value Value to set for the error property.
    */
    public function setError(?ProblemDetails $value): void {
        $this->getBackingStore()->set('error', $value);
    }

    /**
     * Sets the index property value. Zero-based position of the item in the request
     * @param int|null $value Value to set for the index property.
    */
    public function setIndex(?int $value): void {
        $this->getBackingStore()->set('index', $value);
    }

    /**
     * Sets the status property value. created or updated on success; failed when the item was rejected
     * @param ContactBatchStatus|null $value Value to set for the status property.
    */
    public function setStatus(?ContactBatchStatus $value): void {
        $this->getBackingStore()->set('status', $value);
    }

    /**
     * Sets the warnings property value. Traits of the item worth a look; absent when there are none or the item failed
     * @param array<ContactBatchWarning>|null $value Value to set for the warnings property.
    */
    public function setWarnings(?array $value): void {
        $this->getBackingStore()->set('warnings', $value);
    }

}
