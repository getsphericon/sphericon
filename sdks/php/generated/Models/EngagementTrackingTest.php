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
 * Composed type wrapper for classes EngagementTrackingStateTest, PresenceTest
*/
class EngagementTrackingTest implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingTest {
        $result = new EngagementTrackingTest();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('text' === $mappingValue) {
                $result->setEngagementTrackingStateTest(new EngagementTrackingStateTest());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTest(new PresenceTest());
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
     * Gets the EngagementTrackingStateTest property value. Composed type representation for type EngagementTrackingStateTest
     * @return EngagementTrackingStateTest|null
    */
    public function getEngagementTrackingStateTest(): ?EngagementTrackingStateTest {
        $val = $this->getBackingStore()->get('engagementTrackingStateTest');
        if (is_null($val) || $val instanceof EngagementTrackingStateTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingStateTest'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEngagementTrackingStateTest() !== null) {
            return $this->getEngagementTrackingStateTest()->getFieldDeserializers();
        } else if ($this->getPresenceTest() !== null) {
            return $this->getPresenceTest()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the PresenceTest property value. Composed type representation for type PresenceTest
     * @return PresenceTest|null
    */
    public function getPresenceTest(): ?PresenceTest {
        $val = $this->getBackingStore()->get('presenceTest');
        if (is_null($val) || $val instanceof PresenceTest) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'presenceTest'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getEngagementTrackingStateTest() !== null) {
            $writer->writeObjectValue(null, $this->getEngagementTrackingStateTest());
        } else if ($this->getPresenceTest() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTest());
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
     * Sets the EngagementTrackingStateTest property value. Composed type representation for type EngagementTrackingStateTest
     * @param EngagementTrackingStateTest|null $value Value to set for the EngagementTrackingStateTest property.
    */
    public function setEngagementTrackingStateTest(?EngagementTrackingStateTest $value): void {
        $this->getBackingStore()->set('engagementTrackingStateTest', $value);
    }

    /**
     * Sets the PresenceTest property value. Composed type representation for type PresenceTest
     * @param PresenceTest|null $value Value to set for the PresenceTest property.
    */
    public function setPresenceTest(?PresenceTest $value): void {
        $this->getBackingStore()->set('presenceTest', $value);
    }

}
