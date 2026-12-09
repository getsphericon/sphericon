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
 * Composed type wrapper for classes AwaitedSourceInput, HttpSourceInput, TriggerSourceInput
*/
class BranchPropertySourceInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BranchPropertySourceInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BranchPropertySourceInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BranchPropertySourceInput {
        $result = new BranchPropertySourceInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('awaited' === $mappingValue) {
                $result->setAwaitedSourceInput(new AwaitedSourceInput());
            } else if ('http' === $mappingValue) {
                $result->setHttpSourceInput(new HttpSourceInput());
            } else if ('trigger' === $mappingValue) {
                $result->setTriggerSourceInput(new TriggerSourceInput());
            }
        }
        return $result;
    }

    /**
     * Gets the AwaitedSourceInput property value. Composed type representation for type AwaitedSourceInput
     * @return AwaitedSourceInput|null
    */
    public function getAwaitedSourceInput(): ?AwaitedSourceInput {
        $val = $this->getBackingStore()->get('awaitedSourceInput');
        if (is_null($val) || $val instanceof AwaitedSourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedSourceInput'");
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
        if ($this->getAwaitedSourceInput() !== null) {
            return $this->getAwaitedSourceInput()->getFieldDeserializers();
        } else if ($this->getHttpSourceInput() !== null) {
            return $this->getHttpSourceInput()->getFieldDeserializers();
        } else if ($this->getTriggerSourceInput() !== null) {
            return $this->getTriggerSourceInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpSourceInput property value. Composed type representation for type HttpSourceInput
     * @return HttpSourceInput|null
    */
    public function getHttpSourceInput(): ?HttpSourceInput {
        $val = $this->getBackingStore()->get('httpSourceInput');
        if (is_null($val) || $val instanceof HttpSourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpSourceInput'");
    }

    /**
     * Gets the TriggerSourceInput property value. Composed type representation for type TriggerSourceInput
     * @return TriggerSourceInput|null
    */
    public function getTriggerSourceInput(): ?TriggerSourceInput {
        $val = $this->getBackingStore()->get('triggerSourceInput');
        if (is_null($val) || $val instanceof TriggerSourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'triggerSourceInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAwaitedSourceInput() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedSourceInput());
        } else if ($this->getHttpSourceInput() !== null) {
            $writer->writeObjectValue(null, $this->getHttpSourceInput());
        } else if ($this->getTriggerSourceInput() !== null) {
            $writer->writeObjectValue(null, $this->getTriggerSourceInput());
        }
    }

    /**
     * Sets the AwaitedSourceInput property value. Composed type representation for type AwaitedSourceInput
     * @param AwaitedSourceInput|null $value Value to set for the AwaitedSourceInput property.
    */
    public function setAwaitedSourceInput(?AwaitedSourceInput $value): void {
        $this->getBackingStore()->set('awaitedSourceInput', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the HttpSourceInput property value. Composed type representation for type HttpSourceInput
     * @param HttpSourceInput|null $value Value to set for the HttpSourceInput property.
    */
    public function setHttpSourceInput(?HttpSourceInput $value): void {
        $this->getBackingStore()->set('httpSourceInput', $value);
    }

    /**
     * Sets the TriggerSourceInput property value. Composed type representation for type TriggerSourceInput
     * @param TriggerSourceInput|null $value Value to set for the TriggerSourceInput property.
    */
    public function setTriggerSourceInput(?TriggerSourceInput $value): void {
        $this->getBackingStore()->set('triggerSourceInput', $value);
    }

}
