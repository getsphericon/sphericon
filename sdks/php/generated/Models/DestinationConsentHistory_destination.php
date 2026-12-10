<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes DestinationConsentHistory_destinationMember1, string
*/
class DestinationConsentHistory_destination implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DestinationConsentHistory_destination and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DestinationConsentHistory_destination
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DestinationConsentHistory_destination {
        $result = new DestinationConsentHistory_destination();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setDestinationConsentHistoryDestinationMember1(new DestinationConsentHistory_destinationMember1());
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the DestinationConsentHistory_destinationMember1 property value. Composed type representation for type DestinationConsentHistory_destinationMember1
     * @return DestinationConsentHistory_destinationMember1|null
    */
    public function getDestinationConsentHistoryDestinationMember1(): ?DestinationConsentHistory_destinationMember1 {
        $val = $this->getBackingStore()->get('destinationConsentHistory_destinationMember1');
        if (is_null($val) || $val instanceof DestinationConsentHistory_destinationMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destinationConsentHistory_destinationMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getDestinationConsentHistoryDestinationMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getDestinationConsentHistoryDestinationMember1());
        }
        return [];
    }

    /**
     * Gets the string property value. Composed type representation for type string
     * @return string|null
    */
    public function getString(): ?string {
        $val = $this->getBackingStore()->get('string');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'string'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getDestinationConsentHistoryDestinationMember1());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the DestinationConsentHistory_destinationMember1 property value. Composed type representation for type DestinationConsentHistory_destinationMember1
     * @param DestinationConsentHistory_destinationMember1|null $value Value to set for the DestinationConsentHistory_destinationMember1 property.
    */
    public function setDestinationConsentHistoryDestinationMember1(?DestinationConsentHistory_destinationMember1 $value): void {
        $this->getBackingStore()->set('destinationConsentHistory_destinationMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
