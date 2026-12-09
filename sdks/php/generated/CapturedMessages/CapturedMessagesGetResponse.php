<?php

namespace Sphericon\Generated\CapturedMessages;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;
use Sphericon\Generated\Models\CapturedMessageSummary;

/**
 * Paginated response
*/
class CapturedMessagesGetResponse implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CapturedMessagesGetResponse and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CapturedMessagesGetResponse
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CapturedMessagesGetResponse {
        return new CapturedMessagesGetResponse();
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
            'items' => fn(ParseNode $n) => $o->setItems($n->getCollectionOfObjectValues([CapturedMessageSummary::class, 'createFromDiscriminatorValue'])),
            'page' => fn(ParseNode $n) => $o->setPage($n->getIntegerValue()),
            'pageSize' => fn(ParseNode $n) => $o->setPageSize($n->getIntegerValue()),
            'totalItems' => fn(ParseNode $n) => $o->setTotalItems($n->getIntegerValue()),
            'totalPages' => fn(ParseNode $n) => $o->setTotalPages($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the items property value. List of items
     * @return array<CapturedMessageSummary>|null
    */
    public function getItems(): ?array {
        $val = $this->getBackingStore()->get('items');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, CapturedMessageSummary::class);
            /** @var array<CapturedMessageSummary>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'items'");
    }

    /**
     * Gets the page property value. Page number (1-based)
     * @return int|null
    */
    public function getPage(): ?int {
        $val = $this->getBackingStore()->get('page');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'page'");
    }

    /**
     * Gets the pageSize property value. Page size
     * @return int|null
    */
    public function getPageSize(): ?int {
        $val = $this->getBackingStore()->get('pageSize');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'pageSize'");
    }

    /**
     * Gets the totalItems property value. Total number of elements
     * @return int|null
    */
    public function getTotalItems(): ?int {
        $val = $this->getBackingStore()->get('totalItems');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'totalItems'");
    }

    /**
     * Gets the totalPages property value. Total number of pages
     * @return int|null
    */
    public function getTotalPages(): ?int {
        $val = $this->getBackingStore()->get('totalPages');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'totalPages'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('items', $this->getItems());
        $writer->writeIntegerValue('page', $this->getPage());
        $writer->writeIntegerValue('pageSize', $this->getPageSize());
        $writer->writeIntegerValue('totalItems', $this->getTotalItems());
        $writer->writeIntegerValue('totalPages', $this->getTotalPages());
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
     * Sets the items property value. List of items
     * @param array<CapturedMessageSummary>|null $value Value to set for the items property.
    */
    public function setItems(?array $value): void {
        $this->getBackingStore()->set('items', $value);
    }

    /**
     * Sets the page property value. Page number (1-based)
     * @param int|null $value Value to set for the page property.
    */
    public function setPage(?int $value): void {
        $this->getBackingStore()->set('page', $value);
    }

    /**
     * Sets the pageSize property value. Page size
     * @param int|null $value Value to set for the pageSize property.
    */
    public function setPageSize(?int $value): void {
        $this->getBackingStore()->set('pageSize', $value);
    }

    /**
     * Sets the totalItems property value. Total number of elements
     * @param int|null $value Value to set for the totalItems property.
    */
    public function setTotalItems(?int $value): void {
        $this->getBackingStore()->set('totalItems', $value);
    }

    /**
     * Sets the totalPages property value. Total number of pages
     * @param int|null $value Value to set for the totalPages property.
    */
    public function setTotalPages(?int $value): void {
        $this->getBackingStore()->set('totalPages', $value);
    }

}
