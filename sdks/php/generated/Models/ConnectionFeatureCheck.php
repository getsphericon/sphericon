<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class ConnectionFeatureCheck implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionFeatureCheck and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionFeatureCheck
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionFeatureCheck {
        return new ConnectionFeatureCheck();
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
     * Gets the availability property value. Whether an account check found the account, a permission or a feature available.
     * @return ConnectionCheckState|null
    */
    public function getAvailability(): ?ConnectionCheckState {
        $val = $this->getBackingStore()->get('availability');
        if (is_null($val) || $val instanceof ConnectionCheckState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'availability'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the capability property value. A capability an installed adapter offers.
     * @return ProviderCapability|null
    */
    public function getCapability(): ?ProviderCapability {
        $val = $this->getBackingStore()->get('capability');
        if (is_null($val) || $val instanceof ProviderCapability) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'capability'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'availability' => fn(ParseNode $n) => $o->setAvailability($n->getEnumValue(ConnectionCheckState::class)),
            'capability' => fn(ParseNode $n) => $o->setCapability($n->getEnumValue(ProviderCapability::class)),
            'hookState' => fn(ParseNode $n) => $o->setHookState($n->getEnumValue(ConnectionHookState::class)),
            'issue' => fn(ParseNode $n) => $o->setIssue($n->getEnumValue(ConnectionCheckIssue::class)),
        ];
    }

    /**
     * Gets the hookState property value. Present for delivery callbacks only.
     * @return ConnectionHookState|null
    */
    public function getHookState(): ?ConnectionHookState {
        $val = $this->getBackingStore()->get('hookState');
        if (is_null($val) || $val instanceof ConnectionHookState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hookState'");
    }

    /**
     * Gets the issue property value. Absent when the check found nothing in the feature's way.
     * @return ConnectionCheckIssue|null
    */
    public function getIssue(): ?ConnectionCheckIssue {
        $val = $this->getBackingStore()->get('issue');
        if (is_null($val) || $val instanceof ConnectionCheckIssue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'issue'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('availability', $this->getAvailability());
        $writer->writeEnumValue('capability', $this->getCapability());
        $writer->writeEnumValue('hookState', $this->getHookState());
        $writer->writeEnumValue('issue', $this->getIssue());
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
     * Sets the availability property value. Whether an account check found the account, a permission or a feature available.
     * @param ConnectionCheckState|null $value Value to set for the availability property.
    */
    public function setAvailability(?ConnectionCheckState $value): void {
        $this->getBackingStore()->set('availability', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the capability property value. A capability an installed adapter offers.
     * @param ProviderCapability|null $value Value to set for the capability property.
    */
    public function setCapability(?ProviderCapability $value): void {
        $this->getBackingStore()->set('capability', $value);
    }

    /**
     * Sets the hookState property value. Present for delivery callbacks only.
     * @param ConnectionHookState|null $value Value to set for the hookState property.
    */
    public function setHookState(?ConnectionHookState $value): void {
        $this->getBackingStore()->set('hookState', $value);
    }

    /**
     * Sets the issue property value. Absent when the check found nothing in the feature's way.
     * @param ConnectionCheckIssue|null $value Value to set for the issue property.
    */
    public function setIssue(?ConnectionCheckIssue $value): void {
        $this->getBackingStore()->set('issue', $value);
    }

}
