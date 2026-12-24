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
 * A top-level property seen on the recent Events of an action
*/
class EventPropertyResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventPropertyResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventPropertyResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventPropertyResource {
        return new EventPropertyResource();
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
     * Gets the events property value. How many of the sampled Events have the property
     * @return int|null
    */
    public function getEvents(): ?int {
        $val = $this->getBackingStore()->get('events');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'events'");
    }

    /**
     * Gets the examples property value. Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order's number
     * @return array<string>|null
    */
    public function getExamples(): ?array {
        $val = $this->getBackingStore()->get('examples');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'examples'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'events' => fn(ParseNode $n) => $o->setEvents($n->getIntegerValue()),
            'examples' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setExamples($val);
            },
            'key' => fn(ParseNode $n) => $o->setKey($n->getStringValue()),
            'types' => fn(ParseNode $n) => $o->setTypes($n->getCollectionOfEnumValues(EventPropertyType::class)),
        ];
    }

    /**
     * Gets the key property value. The property's key
     * @return string|null
    */
    public function getKey(): ?string {
        $val = $this->getBackingStore()->get('key');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'key'");
    }

    /**
     * Gets the types property value. Every type its values had, the most frequent first. A test of another type never holds
     * @return array<EventPropertyType>|null
    */
    public function getTypes(): ?array {
        $val = $this->getBackingStore()->get('types');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EventPropertyType::class);
            /** @var array<EventPropertyType>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'types'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('events', $this->getEvents());
        $writer->writeCollectionOfPrimitiveValues('examples', $this->getExamples());
        $writer->writeStringValue('key', $this->getKey());
        $writer->writeCollectionOfEnumValues('types', $this->getTypes());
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
     * Sets the events property value. How many of the sampled Events have the property
     * @param int|null $value Value to set for the events property.
    */
    public function setEvents(?int $value): void {
        $this->getBackingStore()->set('events', $value);
    }

    /**
     * Sets the examples property value. Up to five of its most frequent values, the most frequent first: short texts, numbers and booleans that at least two of the sampled Events share. Empty when no value repeats, as with an order's number
     * @param array<string>|null $value Value to set for the examples property.
    */
    public function setExamples(?array $value): void {
        $this->getBackingStore()->set('examples', $value);
    }

    /**
     * Sets the key property value. The property's key
     * @param string|null $value Value to set for the key property.
    */
    public function setKey(?string $value): void {
        $this->getBackingStore()->set('key', $value);
    }

    /**
     * Sets the types property value. Every type its values had, the most frequent first. A test of another type never holds
     * @param array<EventPropertyType>|null $value Value to set for the types property.
    */
    public function setTypes(?array $value): void {
        $this->getBackingStore()->set('types', $value);
    }

}
