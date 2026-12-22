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
 * A page of a list read by number, with the exact totals of the list. A page past the last onehas no `items` and the same totals. Its query carries TypeSpec's page-number paging decorators,so an operation marked `@list` that answers it and spreads `NumberedQuery` is one an SDK generatorcan page through.
*/
class StoreOrderEventHistory implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new StoreOrderEventHistory and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return StoreOrderEventHistory
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): StoreOrderEventHistory {
        return new StoreOrderEventHistory();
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
            'items' => fn(ParseNode $n) => $o->setItems($n->getCollectionOfObjectValues([StoreOrderEvent::class, 'createFromDiscriminatorValue'])),
            'totalItems' => fn(ParseNode $n) => $o->setTotalItems($n->getIntegerValue()),
            'totalPages' => fn(ParseNode $n) => $o->setTotalPages($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the items property value. The items of the page, in the order of the list
     * @return array<StoreOrderEvent>|null
    */
    public function getItems(): ?array {
        $val = $this->getBackingStore()->get('items');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, StoreOrderEvent::class);
            /** @var array<StoreOrderEvent>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'items'");
    }

    /**
     * Gets the totalItems property value. How many items the whole list holds, whatever the page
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
     * Gets the totalPages property value. How many pages the list holds at this `pageSize`; 0 for an empty list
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
     * Sets the items property value. The items of the page, in the order of the list
     * @param array<StoreOrderEvent>|null $value Value to set for the items property.
    */
    public function setItems(?array $value): void {
        $this->getBackingStore()->set('items', $value);
    }

    /**
     * Sets the totalItems property value. How many items the whole list holds, whatever the page
     * @param int|null $value Value to set for the totalItems property.
    */
    public function setTotalItems(?int $value): void {
        $this->getBackingStore()->set('totalItems', $value);
    }

    /**
     * Sets the totalPages property value. How many pages the list holds at this `pageSize`; 0 for an empty list
     * @param int|null $value Value to set for the totalPages property.
    */
    public function setTotalPages(?int $value): void {
        $this->getBackingStore()->set('totalPages', $value);
    }

}
