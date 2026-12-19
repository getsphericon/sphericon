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
 * Installed Provider metadata independent of any connected account.
*/
class ProviderCatalogEntry implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ProviderCatalogEntry and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ProviderCatalogEntry
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ProviderCatalogEntry {
        return new ProviderCatalogEntry();
    }

    /**
     * Gets the accountSchema property value. The accountSchema property
     * @return string|null
    */
    public function getAccountSchema(): ?string {
        $val = $this->getBackingStore()->get('accountSchema');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accountSchema'");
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
     * Gets the capabilities property value. The capabilities property
     * @return array<ProviderCapability>|null
    */
    public function getCapabilities(): ?array {
        $val = $this->getBackingStore()->get('capabilities');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ProviderCapability::class);
            /** @var array<ProviderCapability>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'capabilities'");
    }

    /**
     * Gets the categories property value. The categories property
     * @return array<ProviderCategory>|null
    */
    public function getCategories(): ?array {
        $val = $this->getBackingStore()->get('categories');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ProviderCategory::class);
            /** @var array<ProviderCategory>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'categories'");
    }

    /**
     * Gets the description property value. The description property
     * @return string|null
    */
    public function getDescription(): ?string {
        $val = $this->getBackingStore()->get('description');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'description'");
    }

    /**
     * Gets the displayName property value. The displayName property
     * @return string|null
    */
    public function getDisplayName(): ?string {
        $val = $this->getBackingStore()->get('displayName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'displayName'");
    }

    /**
     * Gets the documentationUrl property value. The documentationUrl property
     * @return string|null
    */
    public function getDocumentationUrl(): ?string {
        $val = $this->getBackingStore()->get('documentationUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'documentationUrl'");
    }

    /**
     * Gets the eventSourceAvailable property value. The selected adapter is available and supports Event source intake.
     * @return bool|null
    */
    public function getEventSourceAvailable(): ?bool {
        $val = $this->getBackingStore()->get('eventSourceAvailable');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventSourceAvailable'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accountSchema' => fn(ParseNode $n) => $o->setAccountSchema($n->getStringValue()),
            'capabilities' => fn(ParseNode $n) => $o->setCapabilities($n->getCollectionOfEnumValues(ProviderCapability::class)),
            'categories' => fn(ParseNode $n) => $o->setCategories($n->getCollectionOfEnumValues(ProviderCategory::class)),
            'description' => fn(ParseNode $n) => $o->setDescription($n->getStringValue()),
            'displayName' => fn(ParseNode $n) => $o->setDisplayName($n->getStringValue()),
            'documentationUrl' => fn(ParseNode $n) => $o->setDocumentationUrl($n->getStringValue()),
            'eventSourceAvailable' => fn(ParseNode $n) => $o->setEventSourceAvailable($n->getBooleanValue()),
            'iconUrl' => fn(ParseNode $n) => $o->setIconUrl($n->getStringValue()),
            'maturity' => fn(ParseNode $n) => $o->setMaturity($n->getEnumValue(ProviderMaturity::class)),
            'providerId' => fn(ParseNode $n) => $o->setProviderId($n->getStringValue()),
            'setup' => fn(ParseNode $n) => $o->setSetup($n->getEnumValue(ProviderSetup::class)),
            'setupInstructions' => fn(ParseNode $n) => $o->setSetupInstructions($n->getStringValue()),
            'smsSendSchema' => fn(ParseNode $n) => $o->setSmsSendSchema($n->getStringValue()),
            'unsupported' => fn(ParseNode $n) => $o->setUnsupported($n->getObjectValue([ProviderUnsupported::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the iconUrl property value. The iconUrl property
     * @return string|null
    */
    public function getIconUrl(): ?string {
        $val = $this->getBackingStore()->get('iconUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'iconUrl'");
    }

    /**
     * Gets the maturity property value. How far the adapter is along; absent when its manifest names none.
     * @return ProviderMaturity|null
    */
    public function getMaturity(): ?ProviderMaturity {
        $val = $this->getBackingStore()->get('maturity');
        if (is_null($val) || $val instanceof ProviderMaturity) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maturity'");
    }

    /**
     * Gets the providerId property value. The providerId property
     * @return string|null
    */
    public function getProviderId(): ?string {
        $val = $this->getBackingStore()->get('providerId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerId'");
    }

    /**
     * Gets the setup property value. How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back.
     * @return ProviderSetup|null
    */
    public function getSetup(): ?ProviderSetup {
        $val = $this->getBackingStore()->get('setup');
        if (is_null($val) || $val instanceof ProviderSetup) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setup'");
    }

    /**
     * Gets the setupInstructions property value. The setupInstructions property
     * @return string|null
    */
    public function getSetupInstructions(): ?string {
        $val = $this->getBackingStore()->get('setupInstructions');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setupInstructions'");
    }

    /**
     * Gets the smsSendSchema property value. The smsSendSchema property
     * @return string|null
    */
    public function getSmsSendSchema(): ?string {
        $val = $this->getBackingStore()->get('smsSendSchema');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsSendSchema'");
    }

    /**
     * Gets the unsupported property value. Present when `setup` is `unsupportedProvider` because of a setup schema.
     * @return ProviderUnsupported|null
    */
    public function getUnsupported(): ?ProviderUnsupported {
        $val = $this->getBackingStore()->get('unsupported');
        if (is_null($val) || $val instanceof ProviderUnsupported) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsupported'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accountSchema', $this->getAccountSchema());
        $writer->writeCollectionOfEnumValues('capabilities', $this->getCapabilities());
        $writer->writeCollectionOfEnumValues('categories', $this->getCategories());
        $writer->writeStringValue('description', $this->getDescription());
        $writer->writeStringValue('displayName', $this->getDisplayName());
        $writer->writeStringValue('documentationUrl', $this->getDocumentationUrl());
        $writer->writeBooleanValue('eventSourceAvailable', $this->getEventSourceAvailable());
        $writer->writeStringValue('iconUrl', $this->getIconUrl());
        $writer->writeEnumValue('maturity', $this->getMaturity());
        $writer->writeStringValue('providerId', $this->getProviderId());
        $writer->writeEnumValue('setup', $this->getSetup());
        $writer->writeStringValue('setupInstructions', $this->getSetupInstructions());
        $writer->writeStringValue('smsSendSchema', $this->getSmsSendSchema());
        $writer->writeObjectValue('unsupported', $this->getUnsupported());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the accountSchema property value. The accountSchema property
     * @param string|null $value Value to set for the accountSchema property.
    */
    public function setAccountSchema(?string $value): void {
        $this->getBackingStore()->set('accountSchema', $value);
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
     * Sets the capabilities property value. The capabilities property
     * @param array<ProviderCapability>|null $value Value to set for the capabilities property.
    */
    public function setCapabilities(?array $value): void {
        $this->getBackingStore()->set('capabilities', $value);
    }

    /**
     * Sets the categories property value. The categories property
     * @param array<ProviderCategory>|null $value Value to set for the categories property.
    */
    public function setCategories(?array $value): void {
        $this->getBackingStore()->set('categories', $value);
    }

    /**
     * Sets the description property value. The description property
     * @param string|null $value Value to set for the description property.
    */
    public function setDescription(?string $value): void {
        $this->getBackingStore()->set('description', $value);
    }

    /**
     * Sets the displayName property value. The displayName property
     * @param string|null $value Value to set for the displayName property.
    */
    public function setDisplayName(?string $value): void {
        $this->getBackingStore()->set('displayName', $value);
    }

    /**
     * Sets the documentationUrl property value. The documentationUrl property
     * @param string|null $value Value to set for the documentationUrl property.
    */
    public function setDocumentationUrl(?string $value): void {
        $this->getBackingStore()->set('documentationUrl', $value);
    }

    /**
     * Sets the eventSourceAvailable property value. The selected adapter is available and supports Event source intake.
     * @param bool|null $value Value to set for the eventSourceAvailable property.
    */
    public function setEventSourceAvailable(?bool $value): void {
        $this->getBackingStore()->set('eventSourceAvailable', $value);
    }

    /**
     * Sets the iconUrl property value. The iconUrl property
     * @param string|null $value Value to set for the iconUrl property.
    */
    public function setIconUrl(?string $value): void {
        $this->getBackingStore()->set('iconUrl', $value);
    }

    /**
     * Sets the maturity property value. How far the adapter is along; absent when its manifest names none.
     * @param ProviderMaturity|null $value Value to set for the maturity property.
    */
    public function setMaturity(?ProviderMaturity $value): void {
        $this->getBackingStore()->set('maturity', $value);
    }

    /**
     * Sets the providerId property value. The providerId property
     * @param string|null $value Value to set for the providerId property.
    */
    public function setProviderId(?string $value): void {
        $this->getBackingStore()->set('providerId', $value);
    }

    /**
     * Sets the setup property value. How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back.
     * @param ProviderSetup|null $value Value to set for the setup property.
    */
    public function setSetup(?ProviderSetup $value): void {
        $this->getBackingStore()->set('setup', $value);
    }

    /**
     * Sets the setupInstructions property value. The setupInstructions property
     * @param string|null $value Value to set for the setupInstructions property.
    */
    public function setSetupInstructions(?string $value): void {
        $this->getBackingStore()->set('setupInstructions', $value);
    }

    /**
     * Sets the smsSendSchema property value. The smsSendSchema property
     * @param string|null $value Value to set for the smsSendSchema property.
    */
    public function setSmsSendSchema(?string $value): void {
        $this->getBackingStore()->set('smsSendSchema', $value);
    }

    /**
     * Sets the unsupported property value. Present when `setup` is `unsupportedProvider` because of a setup schema.
     * @param ProviderUnsupported|null $value Value to set for the unsupported property.
    */
    public function setUnsupported(?ProviderUnsupported $value): void {
        $this->getBackingStore()->set('unsupported', $value);
    }

}
