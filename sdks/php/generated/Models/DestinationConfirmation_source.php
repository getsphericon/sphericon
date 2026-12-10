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
 * Composed type wrapper for classes DestinationConfirmation_sourceMember1, string
*/
class DestinationConfirmation_source implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DestinationConfirmation_source and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DestinationConfirmation_source
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DestinationConfirmation_source {
        $result = new DestinationConfirmation_source();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setDestinationConfirmationSourceMember1(new DestinationConfirmation_sourceMember1());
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
     * Gets the DestinationConfirmation_sourceMember1 property value. Composed type representation for type DestinationConfirmation_sourceMember1
     * @return DestinationConfirmation_sourceMember1|null
    */
    public function getDestinationConfirmationSourceMember1(): ?DestinationConfirmation_sourceMember1 {
        $val = $this->getBackingStore()->get('destinationConfirmation_sourceMember1');
        if (is_null($val) || $val instanceof DestinationConfirmation_sourceMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destinationConfirmation_sourceMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getDestinationConfirmationSourceMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getDestinationConfirmationSourceMember1());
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
            $writer->writeObjectValue(null, $this->getDestinationConfirmationSourceMember1());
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
     * Sets the DestinationConfirmation_sourceMember1 property value. Composed type representation for type DestinationConfirmation_sourceMember1
     * @param DestinationConfirmation_sourceMember1|null $value Value to set for the DestinationConfirmation_sourceMember1 property.
    */
    public function setDestinationConfirmationSourceMember1(?DestinationConfirmation_sourceMember1 $value): void {
        $this->getBackingStore()->set('destinationConfirmation_sourceMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
