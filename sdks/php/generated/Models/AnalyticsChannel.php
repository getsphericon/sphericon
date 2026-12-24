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
 * Composed type wrapper for classes AnalyticsEmailRow, AnalyticsSmsRow, AnalyticsTelegramRow
*/
class AnalyticsChannel implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsChannel and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsChannel
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsChannel {
        $result = new AnalyticsChannel();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setAnalyticsEmailRow(new AnalyticsEmailRow());
            } else if ('sms' === $mappingValue) {
                $result->setAnalyticsSmsRow(new AnalyticsSmsRow());
            } else if ('telegram' === $mappingValue) {
                $result->setAnalyticsTelegramRow(new AnalyticsTelegramRow());
            }
        }
        return $result;
    }

    /**
     * Gets the AnalyticsEmailRow property value. Composed type representation for type AnalyticsEmailRow
     * @return AnalyticsEmailRow|null
    */
    public function getAnalyticsEmailRow(): ?AnalyticsEmailRow {
        $val = $this->getBackingStore()->get('analyticsEmailRow');
        if (is_null($val) || $val instanceof AnalyticsEmailRow) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'analyticsEmailRow'");
    }

    /**
     * Gets the AnalyticsSmsRow property value. Composed type representation for type AnalyticsSmsRow
     * @return AnalyticsSmsRow|null
    */
    public function getAnalyticsSmsRow(): ?AnalyticsSmsRow {
        $val = $this->getBackingStore()->get('analyticsSmsRow');
        if (is_null($val) || $val instanceof AnalyticsSmsRow) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'analyticsSmsRow'");
    }

    /**
     * Gets the AnalyticsTelegramRow property value. Composed type representation for type AnalyticsTelegramRow
     * @return AnalyticsTelegramRow|null
    */
    public function getAnalyticsTelegramRow(): ?AnalyticsTelegramRow {
        $val = $this->getBackingStore()->get('analyticsTelegramRow');
        if (is_null($val) || $val instanceof AnalyticsTelegramRow) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'analyticsTelegramRow'");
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
        if ($this->getAnalyticsEmailRow() !== null) {
            return $this->getAnalyticsEmailRow()->getFieldDeserializers();
        } else if ($this->getAnalyticsSmsRow() !== null) {
            return $this->getAnalyticsSmsRow()->getFieldDeserializers();
        } else if ($this->getAnalyticsTelegramRow() !== null) {
            return $this->getAnalyticsTelegramRow()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAnalyticsEmailRow() !== null) {
            $writer->writeObjectValue(null, $this->getAnalyticsEmailRow());
        } else if ($this->getAnalyticsSmsRow() !== null) {
            $writer->writeObjectValue(null, $this->getAnalyticsSmsRow());
        } else if ($this->getAnalyticsTelegramRow() !== null) {
            $writer->writeObjectValue(null, $this->getAnalyticsTelegramRow());
        }
    }

    /**
     * Sets the AnalyticsEmailRow property value. Composed type representation for type AnalyticsEmailRow
     * @param AnalyticsEmailRow|null $value Value to set for the AnalyticsEmailRow property.
    */
    public function setAnalyticsEmailRow(?AnalyticsEmailRow $value): void {
        $this->getBackingStore()->set('analyticsEmailRow', $value);
    }

    /**
     * Sets the AnalyticsSmsRow property value. Composed type representation for type AnalyticsSmsRow
     * @param AnalyticsSmsRow|null $value Value to set for the AnalyticsSmsRow property.
    */
    public function setAnalyticsSmsRow(?AnalyticsSmsRow $value): void {
        $this->getBackingStore()->set('analyticsSmsRow', $value);
    }

    /**
     * Sets the AnalyticsTelegramRow property value. Composed type representation for type AnalyticsTelegramRow
     * @param AnalyticsTelegramRow|null $value Value to set for the AnalyticsTelegramRow property.
    */
    public function setAnalyticsTelegramRow(?AnalyticsTelegramRow $value): void {
        $this->getBackingStore()->set('analyticsTelegramRow', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

}
