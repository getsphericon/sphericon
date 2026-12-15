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
 * A path of a Split against the first on one figure
*/
class PathComparison implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PathComparison and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PathComparison
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PathComparison {
        return new PathComparison();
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
     * Gets the control property value. The first path of the Split
     * @return ComparedPath|null
    */
    public function getControl(): ?ComparedPath {
        $val = $this->getBackingStore()->get('control');
        if (is_null($val) || $val instanceof ComparedPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'control'");
    }

    /**
     * Gets the difference property value. The path's value minus the control's, given while collecting too
     * @return float|null
    */
    public function getDifference(): ?float {
        $val = $this->getBackingStore()->get('difference');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'difference'");
    }

    /**
     * Gets the direction property value. Whether the path is better or worse than the control; present only when `status` is `significant`
     * @return ComparisonDirection|null
    */
    public function getDirection(): ?ComparisonDirection {
        $val = $this->getBackingStore()->get('direction');
        if (is_null($val) || $val instanceof ComparisonDirection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'direction'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'control' => fn(ParseNode $n) => $o->setControl($n->getObjectValue([ComparedPath::class, 'createFromDiscriminatorValue'])),
            'difference' => fn(ParseNode $n) => $o->setDifference($n->getFloatValue()),
            'direction' => fn(ParseNode $n) => $o->setDirection($n->getEnumValue(ComparisonDirection::class)),
            'figure' => fn(ParseNode $n) => $o->setFigure($n->getEnumValue(ComparedFigure::class)),
            'lower' => fn(ParseNode $n) => $o->setLower($n->getFloatValue()),
            'path' => fn(ParseNode $n) => $o->setPath($n->getObjectValue([ComparedPath::class, 'createFromDiscriminatorValue'])),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getEnumValue(ComparisonStatus::class)),
            'upper' => fn(ParseNode $n) => $o->setUpper($n->getFloatValue()),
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
     * Gets the lower property value. The lower bound of the true difference at 95% shared over the Split's comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
     * @return float|null
    */
    public function getLower(): ?float {
        $val = $this->getBackingStore()->get('lower');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lower'");
    }

    /**
     * Gets the path property value. The path compared with it
     * @return ComparedPath|null
    */
    public function getPath(): ?ComparedPath {
        $val = $this->getBackingStore()->get('path');
        if (is_null($val) || $val instanceof ComparedPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'path'");
    }

    /**
     * Gets the status property value. What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
     * @return ComparisonStatus|null
    */
    public function getStatus(): ?ComparisonStatus {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || $val instanceof ComparisonStatus) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Gets the upper property value. The upper bound of the true difference, absent as `lower` is
     * @return float|null
    */
    public function getUpper(): ?float {
        $val = $this->getBackingStore()->get('upper');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'upper'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('control', $this->getControl());
        $writer->writeFloatValue('difference', $this->getDifference());
        $writer->writeEnumValue('direction', $this->getDirection());
        $writer->writeEnumValue('figure', $this->getFigure());
        $writer->writeFloatValue('lower', $this->getLower());
        $writer->writeObjectValue('path', $this->getPath());
        $writer->writeEnumValue('status', $this->getStatus());
        $writer->writeFloatValue('upper', $this->getUpper());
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
     * Sets the control property value. The first path of the Split
     * @param ComparedPath|null $value Value to set for the control property.
    */
    public function setControl(?ComparedPath $value): void {
        $this->getBackingStore()->set('control', $value);
    }

    /**
     * Sets the difference property value. The path's value minus the control's, given while collecting too
     * @param float|null $value Value to set for the difference property.
    */
    public function setDifference(?float $value): void {
        $this->getBackingStore()->set('difference', $value);
    }

    /**
     * Sets the direction property value. Whether the path is better or worse than the control; present only when `status` is `significant`
     * @param ComparisonDirection|null $value Value to set for the direction property.
    */
    public function setDirection(?ComparisonDirection $value): void {
        $this->getBackingStore()->set('direction', $value);
    }

    /**
     * Sets the figure property value. What a figure of a Split's comparison is: the share of counted enrollments whose contact recordedthe goal action within the Conversion window, the share of tracked messages clicked, or therevenue per tracked message
     * @param ComparedFigure|null $value Value to set for the figure property.
    */
    public function setFigure(?ComparedFigure $value): void {
        $this->getBackingStore()->set('figure', $value);
    }

    /**
     * Sets the lower property value. The lower bound of the true difference at 95% shared over the Split's comparisons; absent while the interval has no width to give (a side with under two samples, or no variance at all)
     * @param float|null $value Value to set for the lower property.
    */
    public function setLower(?float $value): void {
        $this->getBackingStore()->set('lower', $value);
    }

    /**
     * Sets the path property value. The path compared with it
     * @param ComparedPath|null $value Value to set for the path property.
    */
    public function setPath(?ComparedPath $value): void {
        $this->getBackingStore()->set('path', $value);
    }

    /**
     * Sets the status property value. What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
     * @param ComparisonStatus|null $value Value to set for the status property.
    */
    public function setStatus(?ComparisonStatus $value): void {
        $this->getBackingStore()->set('status', $value);
    }

    /**
     * Sets the upper property value. The upper bound of the true difference, absent as `lower` is
     * @param float|null $value Value to set for the upper property.
    */
    public function setUpper(?float $value): void {
        $this->getBackingStore()->set('upper', $value);
    }

}
