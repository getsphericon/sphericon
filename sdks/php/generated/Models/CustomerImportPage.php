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
 * Counts returned for one page of imported contacts.
*/
class CustomerImportPage implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomerImportPage and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomerImportPage
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomerImportPage {
        return new CustomerImportPage();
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
     * Gets the created property value. The created property
     * @return int|null
    */
    public function getCreated(): ?int {
        $val = $this->getBackingStore()->get('created');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'created'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'created' => fn(ParseNode $n) => $o->setCreated($n->getIntegerValue()),
            'nextPageToken' => fn(ParseNode $n) => $o->setNextPageToken($n->getStringValue()),
            'skipped' => fn(ParseNode $n) => $o->setSkipped($n->getIntegerValue()),
            'updated' => fn(ParseNode $n) => $o->setUpdated($n->getIntegerValue()),
        ];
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
     * Gets the skipped property value. The skipped property
     * @return int|null
    */
    public function getSkipped(): ?int {
        $val = $this->getBackingStore()->get('skipped');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skipped'");
    }

    /**
     * Gets the updated property value. The updated property
     * @return int|null
    */
    public function getUpdated(): ?int {
        $val = $this->getBackingStore()->get('updated');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updated'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('created', $this->getCreated());
        $writer->writeStringValue('nextPageToken', $this->getNextPageToken());
        $writer->writeIntegerValue('skipped', $this->getSkipped());
        $writer->writeIntegerValue('updated', $this->getUpdated());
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
     * Sets the created property value. The created property
     * @param int|null $value Value to set for the created property.
    */
    public function setCreated(?int $value): void {
        $this->getBackingStore()->set('created', $value);
    }

    /**
     * Sets the nextPageToken property value. The nextPageToken property
     * @param string|null $value Value to set for the nextPageToken property.
    */
    public function setNextPageToken(?string $value): void {
        $this->getBackingStore()->set('nextPageToken', $value);
    }

    /**
     * Sets the skipped property value. The skipped property
     * @param int|null $value Value to set for the skipped property.
    */
    public function setSkipped(?int $value): void {
        $this->getBackingStore()->set('skipped', $value);
    }

    /**
     * Sets the updated property value. The updated property
     * @param int|null $value Value to set for the updated property.
    */
    public function setUpdated(?int $value): void {
        $this->getBackingStore()->set('updated', $value);
    }

}
