<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A figure of a Split the comparison does not give, and why
*/
class AbsentFigure implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AbsentFigure and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AbsentFigure
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AbsentFigure {
        return new AbsentFigure();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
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
        $o = $this;
        return  [
            'figure' => fn(ParseNode $n) => $o->setFigure($n->getEnumValue(ComparedFigure::class)),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getEnumValue(AbsentFigureReason::class)),
        ];
    }

    /**
     * Gets the figure property value. What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @return ComparedFigure|null
    */
    public function getFigure(): ?ComparedFigure {
        $val = $this->getBackingStore()->get('figure');
        if (is_null($val) || $val instanceof ComparedFigure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'figure'");
    }

    /**
     * Gets the reason property value. Why a figure of a Split is not given
     * @return AbsentFigureReason|null
    */
    public function getReason(): ?AbsentFigureReason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof AbsentFigureReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('figure', $this->getFigure());
        $writer->writeEnumValue('reason', $this->getReason());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the figure property value. What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @param ComparedFigure|null $value Value to set for the figure property.
    */
    public function setFigure(?ComparedFigure $value): void {
        $this->getBackingStore()->set('figure', $value);
    }

    /**
     * Sets the reason property value. Why a figure of a Split is not given
     * @param AbsentFigureReason|null $value Value to set for the reason property.
    */
    public function setReason(?AbsentFigureReason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

}
