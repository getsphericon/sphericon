<?php

namespace Sphericon\Generated\Broadcasts\Item\TestSend;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Sphericon\Generated\Models\TestSendEmailBroadcastInput;
use Sphericon\Generated\Models\TestSendSmsBroadcastInput;

/**
 * Composed type wrapper for classes TestSendEmailBroadcastInput, TestSendSmsBroadcastInput
*/
class TestSendBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TestSendBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TestSendBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TestSendBroadcastInput {
        $result = new TestSendBroadcastInput();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setTestSendEmailBroadcastInput(new TestSendEmailBroadcastInput());
            } else if ('sms' === $mappingValue) {
                $result->setTestSendSmsBroadcastInput(new TestSendSmsBroadcastInput());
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
        if ($this->getTestSendEmailBroadcastInput() !== null) {
            return $this->getTestSendEmailBroadcastInput()->getFieldDeserializers();
        } else if ($this->getTestSendSmsBroadcastInput() !== null) {
            return $this->getTestSendSmsBroadcastInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the TestSendEmailBroadcastInput property value. Composed type representation for type TestSendEmailBroadcastInput
     * @return TestSendEmailBroadcastInput|null
    */
    public function getTestSendEmailBroadcastInput(): ?TestSendEmailBroadcastInput {
        $val = $this->getBackingStore()->get('testSendEmailBroadcastInput');
        if (is_null($val) || $val instanceof TestSendEmailBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'testSendEmailBroadcastInput'");
    }

    /**
     * Gets the TestSendSmsBroadcastInput property value. Composed type representation for type TestSendSmsBroadcastInput
     * @return TestSendSmsBroadcastInput|null
    */
    public function getTestSendSmsBroadcastInput(): ?TestSendSmsBroadcastInput {
        $val = $this->getBackingStore()->get('testSendSmsBroadcastInput');
        if (is_null($val) || $val instanceof TestSendSmsBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'testSendSmsBroadcastInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getTestSendEmailBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getTestSendEmailBroadcastInput());
        } else if ($this->getTestSendSmsBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getTestSendSmsBroadcastInput());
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
     * Sets the TestSendEmailBroadcastInput property value. Composed type representation for type TestSendEmailBroadcastInput
     * @param TestSendEmailBroadcastInput|null $value Value to set for the TestSendEmailBroadcastInput property.
    */
    public function setTestSendEmailBroadcastInput(?TestSendEmailBroadcastInput $value): void {
        $this->getBackingStore()->set('testSendEmailBroadcastInput', $value);
    }

    /**
     * Sets the TestSendSmsBroadcastInput property value. Composed type representation for type TestSendSmsBroadcastInput
     * @param TestSendSmsBroadcastInput|null $value Value to set for the TestSendSmsBroadcastInput property.
    */
    public function setTestSendSmsBroadcastInput(?TestSendSmsBroadcastInput $value): void {
        $this->getBackingStore()->set('testSendSmsBroadcastInput', $value);
    }

}
