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
 * Composed type wrapper for classes OnceEnrollmentOccurrence, YearlyEnrollmentOccurrence
*/
class EnrollmentOccurrence implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EnrollmentOccurrence and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EnrollmentOccurrence
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EnrollmentOccurrence {
        $result = new EnrollmentOccurrence();
        $mappingValueNode = $parseNode->getChildNode("recurrence");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('once' === $mappingValue) {
                $result->setOnceEnrollmentOccurrence(new OnceEnrollmentOccurrence());
            } else if ('yearly' === $mappingValue) {
                $result->setYearlyEnrollmentOccurrence(new YearlyEnrollmentOccurrence());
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
        if ($this->getOnceEnrollmentOccurrence() !== null) {
            return $this->getOnceEnrollmentOccurrence()->getFieldDeserializers();
        } else if ($this->getYearlyEnrollmentOccurrence() !== null) {
            return $this->getYearlyEnrollmentOccurrence()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the OnceEnrollmentOccurrence property value. Composed type representation for type OnceEnrollmentOccurrence
     * @return OnceEnrollmentOccurrence|null
    */
    public function getOnceEnrollmentOccurrence(): ?OnceEnrollmentOccurrence {
        $val = $this->getBackingStore()->get('onceEnrollmentOccurrence');
        if (is_null($val) || $val instanceof OnceEnrollmentOccurrence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'onceEnrollmentOccurrence'");
    }

    /**
     * Gets the YearlyEnrollmentOccurrence property value. Composed type representation for type YearlyEnrollmentOccurrence
     * @return YearlyEnrollmentOccurrence|null
    */
    public function getYearlyEnrollmentOccurrence(): ?YearlyEnrollmentOccurrence {
        $val = $this->getBackingStore()->get('yearlyEnrollmentOccurrence');
        if (is_null($val) || $val instanceof YearlyEnrollmentOccurrence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'yearlyEnrollmentOccurrence'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getOnceEnrollmentOccurrence() !== null) {
            $writer->writeObjectValue(null, $this->getOnceEnrollmentOccurrence());
        } else if ($this->getYearlyEnrollmentOccurrence() !== null) {
            $writer->writeObjectValue(null, $this->getYearlyEnrollmentOccurrence());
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
     * Sets the OnceEnrollmentOccurrence property value. Composed type representation for type OnceEnrollmentOccurrence
     * @param OnceEnrollmentOccurrence|null $value Value to set for the OnceEnrollmentOccurrence property.
    */
    public function setOnceEnrollmentOccurrence(?OnceEnrollmentOccurrence $value): void {
        $this->getBackingStore()->set('onceEnrollmentOccurrence', $value);
    }

    /**
     * Sets the YearlyEnrollmentOccurrence property value. Composed type representation for type YearlyEnrollmentOccurrence
     * @param YearlyEnrollmentOccurrence|null $value Value to set for the YearlyEnrollmentOccurrence property.
    */
    public function setYearlyEnrollmentOccurrence(?YearlyEnrollmentOccurrence $value): void {
        $this->getBackingStore()->set('yearlyEnrollmentOccurrence', $value);
    }

}
