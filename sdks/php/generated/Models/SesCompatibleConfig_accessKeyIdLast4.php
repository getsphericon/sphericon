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
 * Composed type wrapper for classes SesCompatibleConfig_accessKeyIdLast4Member1, string
*/
class SesCompatibleConfig_accessKeyIdLast4 implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SesCompatibleConfig_accessKeyIdLast4 and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SesCompatibleConfig_accessKeyIdLast4
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SesCompatibleConfig_accessKeyIdLast4 {
        $result = new SesCompatibleConfig_accessKeyIdLast4();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setSesCompatibleConfigAccessKeyIdLast4Member1(new SesCompatibleConfig_accessKeyIdLast4Member1());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getSesCompatibleConfigAccessKeyIdLast4Member1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getSesCompatibleConfigAccessKeyIdLast4Member1());
        }
        return [];
    }

    /**
     * Gets the SesCompatibleConfig_accessKeyIdLast4Member1 property value. Composed type representation for type SesCompatibleConfig_accessKeyIdLast4Member1
     * @return SesCompatibleConfig_accessKeyIdLast4Member1|null
    */
    public function getSesCompatibleConfigAccessKeyIdLast4Member1(): ?SesCompatibleConfig_accessKeyIdLast4Member1 {
        $val = $this->getBackingStore()->get('sesCompatibleConfig_accessKeyIdLast4Member1');
        if (is_null($val) || $val instanceof SesCompatibleConfig_accessKeyIdLast4Member1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesCompatibleConfig_accessKeyIdLast4Member1'");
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
            $writer->writeObjectValue(null, $this->getSesCompatibleConfigAccessKeyIdLast4Member1());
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
     * Sets the SesCompatibleConfig_accessKeyIdLast4Member1 property value. Composed type representation for type SesCompatibleConfig_accessKeyIdLast4Member1
     * @param SesCompatibleConfig_accessKeyIdLast4Member1|null $value Value to set for the SesCompatibleConfig_accessKeyIdLast4Member1 property.
    */
    public function setSesCompatibleConfigAccessKeyIdLast4Member1(?SesCompatibleConfig_accessKeyIdLast4Member1 $value): void {
        $this->getBackingStore()->set('sesCompatibleConfig_accessKeyIdLast4Member1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
