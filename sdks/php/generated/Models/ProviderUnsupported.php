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
 * Why a Provider's setup is `unsupportedProvider`: the problem found in its setup schema.
*/
class ProviderUnsupported implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ProviderUnsupported and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ProviderUnsupported
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ProviderUnsupported {
        return new ProviderUnsupported();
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
            'problem' => fn(ParseNode $n) => $o->setProblem($n->getEnumValue(ProviderSchemaProblem::class)),
            'property' => fn(ParseNode $n) => $o->setProperty($n->getStringValue()),
        ];
    }

    /**
     * Gets the problem property value. Why the app cannot take a Provider's setup schema; the console words each itself.
     * @return ProviderSchemaProblem|null
    */
    public function getProblem(): ?ProviderSchemaProblem {
        $val = $this->getBackingStore()->get('problem');
        if (is_null($val) || $val instanceof ProviderSchemaProblem) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'problem'");
    }

    /**
     * Gets the property property value. The property the problem concerns, absent when it concerns the schema as a whole.
     * @return string|null
    */
    public function getProperty(): ?string {
        $val = $this->getBackingStore()->get('property');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'property'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('problem', $this->getProblem());
        $writer->writeStringValue('property', $this->getProperty());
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
     * Sets the problem property value. Why the app cannot take a Provider's setup schema; the console words each itself.
     * @param ProviderSchemaProblem|null $value Value to set for the problem property.
    */
    public function setProblem(?ProviderSchemaProblem $value): void {
        $this->getBackingStore()->set('problem', $value);
    }

    /**
     * Sets the property property value. The property the problem concerns, absent when it concerns the schema as a whole.
     * @param string|null $value Value to set for the property property.
    */
    public function setProperty(?string $value): void {
        $this->getBackingStore()->set('property', $value);
    }

}
