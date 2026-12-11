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
 * Composed type wrapper for classes CreateSesConfigInput_endpointMember1, string
*/
class CreateSesConfigInput_endpoint implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateSesConfigInput_endpoint and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateSesConfigInput_endpoint
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateSesConfigInput_endpoint {
        $result = new CreateSesConfigInput_endpoint();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setCreateSesConfigInputEndpointMember1(new CreateSesConfigInput_endpointMember1());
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
     * Gets the CreateSesConfigInput_endpointMember1 property value. Composed type representation for type CreateSesConfigInput_endpointMember1
     * @return CreateSesConfigInput_endpointMember1|null
    */
    public function getCreateSesConfigInputEndpointMember1(): ?CreateSesConfigInput_endpointMember1 {
        $val = $this->getBackingStore()->get('createSesConfigInput_endpointMember1');
        if (is_null($val) || $val instanceof CreateSesConfigInput_endpointMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSesConfigInput_endpointMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCreateSesConfigInputEndpointMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getCreateSesConfigInputEndpointMember1());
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
            $writer->writeObjectValue(null, $this->getCreateSesConfigInputEndpointMember1());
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
     * Sets the CreateSesConfigInput_endpointMember1 property value. Composed type representation for type CreateSesConfigInput_endpointMember1
     * @param CreateSesConfigInput_endpointMember1|null $value Value to set for the CreateSesConfigInput_endpointMember1 property.
    */
    public function setCreateSesConfigInputEndpointMember1(?CreateSesConfigInput_endpointMember1 $value): void {
        $this->getBackingStore()->set('createSesConfigInput_endpointMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
