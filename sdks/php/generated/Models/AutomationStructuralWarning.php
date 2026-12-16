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
 * Advice computed from this version's definition. A warning alone never blocks Publish.
*/
class AutomationStructuralWarning implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStructuralWarning and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStructuralWarning
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStructuralWarning {
        return new AutomationStructuralWarning();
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
     * Gets the code property value. The structure that was found
     * @return AutomationStructuralWarningCode|null
    */
    public function getCode(): ?AutomationStructuralWarningCode {
        $val = $this->getBackingStore()->get('code');
        if (is_null($val) || $val instanceof AutomationStructuralWarningCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'code'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'code' => fn(ParseNode $n) => $o->setCode($n->getEnumValue(AutomationStructuralWarningCode::class)),
            'setting' => fn(ParseNode $n) => $o->setSetting($n->getEnumValue(AutomationWarningSetting::class)),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
        ];
    }

    /**
     * Gets the setting property value. The setting to review, when the warning refers to a setting
     * @return AutomationWarningSetting|null
    */
    public function getSetting(): ?AutomationWarningSetting {
        $val = $this->getBackingStore()->get('setting');
        if (is_null($val) || $val instanceof AutomationWarningSetting) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setting'");
    }

    /**
     * Gets the stepId property value. The Step to review, when the warning refers to a Step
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('code', $this->getCode());
        $writer->writeEnumValue('setting', $this->getSetting());
        $writer->writeStringValue('stepId', $this->getStepId());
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
     * Sets the code property value. The structure that was found
     * @param AutomationStructuralWarningCode|null $value Value to set for the code property.
    */
    public function setCode(?AutomationStructuralWarningCode $value): void {
        $this->getBackingStore()->set('code', $value);
    }

    /**
     * Sets the setting property value. The setting to review, when the warning refers to a setting
     * @param AutomationWarningSetting|null $value Value to set for the setting property.
    */
    public function setSetting(?AutomationWarningSetting $value): void {
        $this->getBackingStore()->set('setting', $value);
    }

    /**
     * Sets the stepId property value. The Step to review, when the warning refers to a Step
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

}
