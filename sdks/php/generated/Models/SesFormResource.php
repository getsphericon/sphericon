<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes SesEventPublishingFormResource, SesSnsFormResource
*/
class SesFormResource implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SesFormResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SesFormResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SesFormResource {
        $result = new SesFormResource();
        $mappingValueNode = $parseNode->getChildNode("form");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('eventPublishing' === $mappingValue) {
                $result->setSesEventPublishingFormResource(new SesEventPublishingFormResource());
            } else if ('sns' === $mappingValue) {
                $result->setSesSnsFormResource(new SesSnsFormResource());
            }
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
        if ($this->getSesEventPublishingFormResource() !== null) {
            return $this->getSesEventPublishingFormResource()->getFieldDeserializers();
        } else if ($this->getSesSnsFormResource() !== null) {
            return $this->getSesSnsFormResource()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SesEventPublishingFormResource property value. Composed type representation for type SesEventPublishingFormResource
     * @return SesEventPublishingFormResource|null
    */
    public function getSesEventPublishingFormResource(): ?SesEventPublishingFormResource {
        $val = $this->getBackingStore()->get('sesEventPublishingFormResource');
        if (is_null($val) || $val instanceof SesEventPublishingFormResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesEventPublishingFormResource'");
    }

    /**
     * Gets the SesSnsFormResource property value. Composed type representation for type SesSnsFormResource
     * @return SesSnsFormResource|null
    */
    public function getSesSnsFormResource(): ?SesSnsFormResource {
        $val = $this->getBackingStore()->get('sesSnsFormResource');
        if (is_null($val) || $val instanceof SesSnsFormResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesSnsFormResource'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getSesEventPublishingFormResource() !== null) {
            $writer->writeObjectValue(null, $this->getSesEventPublishingFormResource());
        } else if ($this->getSesSnsFormResource() !== null) {
            $writer->writeObjectValue(null, $this->getSesSnsFormResource());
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
     * Sets the SesEventPublishingFormResource property value. Composed type representation for type SesEventPublishingFormResource
     * @param SesEventPublishingFormResource|null $value Value to set for the SesEventPublishingFormResource property.
    */
    public function setSesEventPublishingFormResource(?SesEventPublishingFormResource $value): void {
        $this->getBackingStore()->set('sesEventPublishingFormResource', $value);
    }

    /**
     * Sets the SesSnsFormResource property value. Composed type representation for type SesSnsFormResource
     * @param SesSnsFormResource|null $value Value to set for the SesSnsFormResource property.
    */
    public function setSesSnsFormResource(?SesSnsFormResource $value): void {
        $this->getBackingStore()->set('sesSnsFormResource', $value);
    }

}
