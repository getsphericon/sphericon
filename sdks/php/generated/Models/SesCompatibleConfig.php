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
 * An SES-compatible service's config without the secret access key
*/
class SesCompatibleConfig implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SesCompatibleConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SesCompatibleConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SesCompatibleConfig {
        return new SesCompatibleConfig();
    }

    /**
     * Gets the accessKeyIdLast4 property value. Last 4 chars of the access key id, for recognition
     * @return SesCompatibleConfig_accessKeyIdLast4|null
    */
    public function getAccessKeyIdLast4(): ?SesCompatibleConfig_accessKeyIdLast4 {
        $val = $this->getBackingStore()->get('accessKeyIdLast4');
        if (is_null($val) || $val instanceof SesCompatibleConfig_accessKeyIdLast4) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accessKeyIdLast4'");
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
     * Gets the configurationSet property value. The SES configuration set every send names; empty when sends go through the account's default pool
     * @return SesConfigurationSetName|null
    */
    public function getConfigurationSet(): ?SesConfigurationSetName {
        $val = $this->getBackingStore()->get('configurationSet');
        if (is_null($val) || $val instanceof SesConfigurationSetName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'configurationSet'");
    }

    /**
     * Gets the configurationSetMissing property value. True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
     * @return bool|null
    */
    public function getConfigurationSetMissing(): ?bool {
        $val = $this->getBackingStore()->get('configurationSetMissing');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'configurationSetMissing'");
    }

    /**
     * Gets the endpoint property value. The service's API endpoint
     * @return string|null
    */
    public function getEndpoint(): ?string {
        $val = $this->getBackingStore()->get('endpoint');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endpoint'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accessKeyIdLast4' => fn(ParseNode $n) => $o->setAccessKeyIdLast4($n->getObjectValue([SesCompatibleConfig_accessKeyIdLast4::class, 'createFromDiscriminatorValue'])),
            'configurationSet' => fn(ParseNode $n) => $o->setConfigurationSet($n->getObjectValue([SesConfigurationSetName::class, 'createFromDiscriminatorValue'])),
            'configurationSetMissing' => fn(ParseNode $n) => $o->setConfigurationSetMissing($n->getBooleanValue()),
            'endpoint' => fn(ParseNode $n) => $o->setEndpoint($n->getStringValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([SesCompatibleConfig_fromName::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SesCompatibleConfig_kind::class)),
            'region' => fn(ParseNode $n) => $o->setRegion($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. The from property
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The fromName property
     * @return SesCompatibleConfig_fromName|null
    */
    public function getFromName(): ?SesCompatibleConfig_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof SesCompatibleConfig_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return SesCompatibleConfig_kind|null
    */
    public function getKind(): ?SesCompatibleConfig_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SesCompatibleConfig_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the region property value. The region property
     * @return string|null
    */
    public function getRegion(): ?string {
        $val = $this->getBackingStore()->get('region');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'region'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('accessKeyIdLast4', $this->getAccessKeyIdLast4());
        $writer->writeObjectValue('configurationSet', $this->getConfigurationSet());
        $writer->writeBooleanValue('configurationSetMissing', $this->getConfigurationSetMissing());
        $writer->writeStringValue('endpoint', $this->getEndpoint());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('region', $this->getRegion());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the accessKeyIdLast4 property value. Last 4 chars of the access key id, for recognition
     * @param SesCompatibleConfig_accessKeyIdLast4|null $value Value to set for the accessKeyIdLast4 property.
    */
    public function setAccessKeyIdLast4(?SesCompatibleConfig_accessKeyIdLast4 $value): void {
        $this->getBackingStore()->set('accessKeyIdLast4', $value);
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
     * Sets the configurationSet property value. The SES configuration set every send names; empty when sends go through the account's default pool
     * @param SesConfigurationSetName|null $value Value to set for the configurationSet property.
    */
    public function setConfigurationSet(?SesConfigurationSetName $value): void {
        $this->getBackingStore()->set('configurationSet', $value);
    }

    /**
     * Sets the configurationSetMissing property value. True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
     * @param bool|null $value Value to set for the configurationSetMissing property.
    */
    public function setConfigurationSetMissing(?bool $value): void {
        $this->getBackingStore()->set('configurationSetMissing', $value);
    }

    /**
     * Sets the endpoint property value. The service's API endpoint
     * @param string|null $value Value to set for the endpoint property.
    */
    public function setEndpoint(?string $value): void {
        $this->getBackingStore()->set('endpoint', $value);
    }

    /**
     * Sets the from property value. The from property
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The fromName property
     * @param SesCompatibleConfig_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?SesCompatibleConfig_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param SesCompatibleConfig_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SesCompatibleConfig_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the region property value. The region property
     * @param string|null $value Value to set for the region property.
    */
    public function setRegion(?string $value): void {
        $this->getBackingStore()->set('region', $value);
    }

}
