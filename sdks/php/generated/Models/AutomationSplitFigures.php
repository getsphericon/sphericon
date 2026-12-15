<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Split of one version, its paths compared with the first (ADR 0192). The figures are those ofthat version's enrollments alone
*/
class AutomationSplitFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationSplitFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationSplitFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationSplitFigures {
        return new AutomationSplitFigures();
    }

    /**
     * Gets the absent property value. The figures not given, each with its reason
     * @return array<AbsentFigure>|null
    */
    public function getAbsent(): ?array {
        $val = $this->getBackingStore()->get('absent');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AbsentFigure::class);
            /** @var array<AbsentFigure>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'absent'");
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
     * Gets the comparisons property value. Each path other than the first against it, on every figure given
     * @return array<PathComparison>|null
    */
    public function getComparisons(): ?array {
        $val = $this->getBackingStore()->get('comparisons');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PathComparison::class);
            /** @var array<PathComparison>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'comparisons'");
    }

    /**
     * Gets the conversionWindowDays property value. How long after an enrollment passes the Split its goal still counts for its path, in days
     * @return int|null
    */
    public function getConversionWindowDays(): ?int {
        $val = $this->getBackingStore()->get('conversionWindowDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'conversionWindowDays'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'absent' => fn(ParseNode $n) => $o->setAbsent($n->getCollectionOfObjectValues([AbsentFigure::class, 'createFromDiscriminatorValue'])),
            'comparisons' => fn(ParseNode $n) => $o->setComparisons($n->getCollectionOfObjectValues([PathComparison::class, 'createFromDiscriminatorValue'])),
            'conversionWindowDays' => fn(ParseNode $n) => $o->setConversionWindowDays($n->getIntegerValue()),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([AutomationSplitPathFigures::class, 'createFromDiscriminatorValue'])),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
            'version' => fn(ParseNode $n) => $o->setVersion($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the paths property value. The Split's paths in order, the control first
     * @return array<AutomationSplitPathFigures>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationSplitPathFigures::class);
            /** @var array<AutomationSplitPathFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the stepId property value. The Split's Step id, the same in every version
     * @return string|null
    */
    public function getStepId(): ?string {
        $val = $this->getBackingStore()->get('stepId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stepId'");
    }

    /**
     * Gets the version property value. The version's number
     * @return int|null
    */
    public function getVersion(): ?int {
        $val = $this->getBackingStore()->get('version');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'version'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('absent', $this->getAbsent());
        $writer->writeCollectionOfObjectValues('comparisons', $this->getComparisons());
        $writer->writeIntegerValue('conversionWindowDays', $this->getConversionWindowDays());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeStringValue('stepId', $this->getStepId());
        $writer->writeIntegerValue('version', $this->getVersion());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the absent property value. The figures not given, each with its reason
     * @param array<AbsentFigure>|null $value Value to set for the absent property.
    */
    public function setAbsent(?array $value): void {
        $this->getBackingStore()->set('absent', $value);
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
     * Sets the comparisons property value. Each path other than the first against it, on every figure given
     * @param array<PathComparison>|null $value Value to set for the comparisons property.
    */
    public function setComparisons(?array $value): void {
        $this->getBackingStore()->set('comparisons', $value);
    }

    /**
     * Sets the conversionWindowDays property value. How long after an enrollment passes the Split its goal still counts for its path, in days
     * @param int|null $value Value to set for the conversionWindowDays property.
    */
    public function setConversionWindowDays(?int $value): void {
        $this->getBackingStore()->set('conversionWindowDays', $value);
    }

    /**
     * Sets the paths property value. The Split's paths in order, the control first
     * @param array<AutomationSplitPathFigures>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the stepId property value. The Split's Step id, the same in every version
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

    /**
     * Sets the version property value. The version's number
     * @param int|null $value Value to set for the version property.
    */
    public function setVersion(?int $value): void {
        $this->getBackingStore()->set('version', $value);
    }

}
