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

class CustomerImportPreview implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomerImportPreview and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomerImportPreview
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomerImportPreview {
        return new CustomerImportPreview();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'fields' => fn(ParseNode $n) => $o->setFields($n->getCollectionOfObjectValues([CustomerImportField::class, 'createFromDiscriminatorValue'])),
            'nextPageToken' => fn(ParseNode $n) => $o->setNextPageToken($n->getStringValue()),
            'settings' => fn(ParseNode $n) => $o->setSettings($n->getObjectValue([CustomerImportSettings::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the fields property value. The fields property
     * @return array<CustomerImportField>|null
    */
    public function getFields(): ?array {
        $val = $this->getBackingStore()->get('fields');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, CustomerImportField::class);
            /** @var array<CustomerImportField>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fields'");
    }

    /**
     * Gets the nextPageToken property value. The nextPageToken property
     * @return string|null
    */
    public function getNextPageToken(): ?string {
        $val = $this->getBackingStore()->get('nextPageToken');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'nextPageToken'");
    }

    /**
     * Gets the settings property value. Selection and saved progress of a Connection's customer Import stream.
     * @return CustomerImportSettings|null
    */
    public function getSettings(): ?CustomerImportSettings {
        $val = $this->getBackingStore()->get('settings');
        if (is_null($val) || $val instanceof CustomerImportSettings) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'settings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('fields', $this->getFields());
        $writer->writeStringValue('nextPageToken', $this->getNextPageToken());
        $writer->writeObjectValue('settings', $this->getSettings());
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
     * Sets the fields property value. The fields property
     * @param array<CustomerImportField>|null $value Value to set for the fields property.
    */
    public function setFields(?array $value): void {
        $this->getBackingStore()->set('fields', $value);
    }

    /**
     * Sets the nextPageToken property value. The nextPageToken property
     * @param string|null $value Value to set for the nextPageToken property.
    */
    public function setNextPageToken(?string $value): void {
        $this->getBackingStore()->set('nextPageToken', $value);
    }

    /**
     * Sets the settings property value. Selection and saved progress of a Connection's customer Import stream.
     * @param CustomerImportSettings|null $value Value to set for the settings property.
    */
    public function setSettings(?CustomerImportSettings $value): void {
        $this->getBackingStore()->set('settings', $value);
    }

}
