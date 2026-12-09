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
 * Composed type wrapper for classes AwaitedSource, HttpSource, TriggerSource
*/
class BranchPropertySource implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BranchPropertySource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BranchPropertySource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BranchPropertySource {
        $result = new BranchPropertySource();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('awaited' === $mappingValue) {
                $result->setAwaitedSource(new AwaitedSource());
            } else if ('http' === $mappingValue) {
                $result->setHttpSource(new HttpSource());
            } else if ('trigger' === $mappingValue) {
                $result->setTriggerSource(new TriggerSource());
            }
        }
        return $result;
    }

    /**
     * Gets the AwaitedSource property value. Composed type representation for type AwaitedSource
     * @return AwaitedSource|null
    */
    public function getAwaitedSource(): ?AwaitedSource {
        $val = $this->getBackingStore()->get('awaitedSource');
        if (is_null($val) || $val instanceof AwaitedSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedSource'");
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
        if ($this->getAwaitedSource() !== null) {
            return $this->getAwaitedSource()->getFieldDeserializers();
        } else if ($this->getHttpSource() !== null) {
            return $this->getHttpSource()->getFieldDeserializers();
        } else if ($this->getTriggerSource() !== null) {
            return $this->getTriggerSource()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpSource property value. Composed type representation for type HttpSource
     * @return HttpSource|null
    */
    public function getHttpSource(): ?HttpSource {
        $val = $this->getBackingStore()->get('httpSource');
        if (is_null($val) || $val instanceof HttpSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpSource'");
    }

    /**
     * Gets the TriggerSource property value. Composed type representation for type TriggerSource
     * @return TriggerSource|null
    */
    public function getTriggerSource(): ?TriggerSource {
        $val = $this->getBackingStore()->get('triggerSource');
        if (is_null($val) || $val instanceof TriggerSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'triggerSource'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAwaitedSource() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedSource());
        } else if ($this->getHttpSource() !== null) {
            $writer->writeObjectValue(null, $this->getHttpSource());
        } else if ($this->getTriggerSource() !== null) {
            $writer->writeObjectValue(null, $this->getTriggerSource());
        }
    }

    /**
     * Sets the AwaitedSource property value. Composed type representation for type AwaitedSource
     * @param AwaitedSource|null $value Value to set for the AwaitedSource property.
    */
    public function setAwaitedSource(?AwaitedSource $value): void {
        $this->getBackingStore()->set('awaitedSource', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the HttpSource property value. Composed type representation for type HttpSource
     * @param HttpSource|null $value Value to set for the HttpSource property.
    */
    public function setHttpSource(?HttpSource $value): void {
        $this->getBackingStore()->set('httpSource', $value);
    }

    /**
     * Sets the TriggerSource property value. Composed type representation for type TriggerSource
     * @param TriggerSource|null $value Value to set for the TriggerSource property.
    */
    public function setTriggerSource(?TriggerSource $value): void {
        $this->getBackingStore()->set('triggerSource', $value);
    }

}
