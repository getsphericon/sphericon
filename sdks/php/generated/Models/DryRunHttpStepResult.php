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
 * The body rendered for a Contact, or the kind of error that stopped it. Nothing is called.
*/
class DryRunHttpStepResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DryRunHttpStepResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DryRunHttpStepResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DryRunHttpStepResult {
        return new DryRunHttpStepResult();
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
     * Gets the body property value. The rendered, valid JSON body. Absent when errorKind is set.
     * @return string|null
    */
    public function getBody(): ?string {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the detail property value. Human-readable detail of the error
     * @return string|null
    */
    public function getDetail(): ?string {
        $val = $this->getBackingStore()->get('detail');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'detail'");
    }

    /**
     * Gets the errorKind property value. Why the body could not be rendered
     * @return AutomationHttpErrorKind|null
    */
    public function getErrorKind(): ?AutomationHttpErrorKind {
        $val = $this->getBackingStore()->get('errorKind');
        if (is_null($val) || $val instanceof AutomationHttpErrorKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'errorKind'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'detail' => fn(ParseNode $n) => $o->setDetail($n->getStringValue()),
            'errorKind' => fn(ParseNode $n) => $o->setErrorKind($n->getEnumValue(AutomationHttpErrorKind::class)),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeStringValue('detail', $this->getDetail());
        $writer->writeEnumValue('errorKind', $this->getErrorKind());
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
     * Sets the body property value. The rendered, valid JSON body. Absent when errorKind is set.
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the detail property value. Human-readable detail of the error
     * @param string|null $value Value to set for the detail property.
    */
    public function setDetail(?string $value): void {
        $this->getBackingStore()->set('detail', $value);
    }

    /**
     * Sets the errorKind property value. Why the body could not be rendered
     * @param AutomationHttpErrorKind|null $value Value to set for the errorKind property.
    */
    public function setErrorKind(?AutomationHttpErrorKind $value): void {
        $this->getBackingStore()->set('errorKind', $value);
    }

}
