<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A sending-provider Integration. Credentials are write-only: the config is returned with secrets redacted.
*/
class IntegrationResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new IntegrationResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return IntegrationResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): IntegrationResource {
        return new IntegrationResource();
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
     * Gets the channel property value. Delivery channel
     * @return IntegrationChannel|null
    */
    public function getChannel(): ?IntegrationChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof IntegrationChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the config property value. Provider config (secrets redacted)
     * @return IntegrationConfig|null
    */
    public function getConfig(): ?IntegrationConfig {
        $val = $this->getBackingStore()->get('config');
        if (is_null($val) || $val instanceof IntegrationConfig) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'config'");
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the discardedAt property value. When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks.
     * @return Timestamp|null
    */
    public function getDiscardedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('discardedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'discardedAt'");
    }

    /**
     * Gets the enabled property value. Whether this integration may be used for sending
     * @return bool|null
    */
    public function getEnabled(): ?bool {
        $val = $this->getBackingStore()->get('enabled');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enabled'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(IntegrationChannel::class)),
            'config' => fn(ParseNode $n) => $o->setConfig($n->getObjectValue([IntegrationConfig::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'discardedAt' => fn(ParseNode $n) => $o->setDiscardedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'enabled' => fn(ParseNode $n) => $o->setEnabled($n->getBooleanValue()),
            'hookUrl' => fn(ParseNode $n) => $o->setHookUrl($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'isDefault' => fn(ParseNode $n) => $o->setIsDefault($n->getBooleanValue()),
            'maxPerDay' => fn(ParseNode $n) => $o->setMaxPerDay($n->getObjectValue([IntegrationResource_maxPerDay::class, 'createFromDiscriminatorValue'])),
            'maxPerSecond' => fn(ParseNode $n) => $o->setMaxPerSecond($n->getObjectValue([IntegrationResource_maxPerSecond::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'params' => fn(ParseNode $n) => $o->setParams($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'preset' => fn(ParseNode $n) => $o->setPreset($n->getObjectValue([IntegrationResource_preset::class, 'createFromDiscriminatorValue'])),
            'provider' => fn(ParseNode $n) => $o->setProvider($n->getEnumValue(IntegrationProvider::class)),
            'providerLimit' => fn(ParseNode $n) => $o->setProviderLimit($n->getObjectValue([ProviderLimitStatus::class, 'createFromDiscriminatorValue'])),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'secretsRetiring' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setSecretsRetiring($val);
            },
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the hookUrl property value. Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset's signature or secret is)
     * @return string|null
    */
    public function getHookUrl(): ?string {
        $val = $this->getBackingStore()->get('hookUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hookUrl'");
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the isDefault property value. Whether this is the default provider for its channel
     * @return bool|null
    */
    public function getIsDefault(): ?bool {
        $val = $this->getBackingStore()->get('isDefault');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'isDefault'");
    }

    /**
     * Gets the maxPerDay property value. Provider limit set on the Integration: most messages per rolling 24 hours; null means none
     * @return IntegrationResource_maxPerDay|null
    */
    public function getMaxPerDay(): ?IntegrationResource_maxPerDay {
        $val = $this->getBackingStore()->get('maxPerDay');
        if (is_null($val) || $val instanceof IntegrationResource_maxPerDay) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerDay'");
    }

    /**
     * Gets the maxPerSecond property value. Provider limit set on the Integration: most messages per second; null means none
     * @return IntegrationResource_maxPerSecond|null
    */
    public function getMaxPerSecond(): ?IntegrationResource_maxPerSecond {
        $val = $this->getBackingStore()->get('maxPerSecond');
        if (is_null($val) || $val instanceof IntegrationResource_maxPerSecond) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxPerSecond'");
    }

    /**
     * Gets the name property value. Human-readable label
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the params property value. The Preset's params as saved. A secret param (`writeOnly` in the Preset's schema) is shown as `********`, never its value
     * @return JsonObject|null
    */
    public function getParams(): ?JsonObject {
        $val = $this->getBackingStore()->get('params');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'params'");
    }

    /**
     * Gets the preset property value. The Preset this Integration's provider callbacks are read with; null when it receives none
     * @return IntegrationResource_preset|null
    */
    public function getPreset(): ?IntegrationResource_preset {
        $val = $this->getBackingStore()->get('preset');
        if (is_null($val) || $val instanceof IntegrationResource_preset) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'preset'");
    }

    /**
     * Gets the provider property value. Concrete provider
     * @return IntegrationProvider|null
    */
    public function getProvider(): ?IntegrationProvider {
        $val = $this->getBackingStore()->get('provider');
        if (is_null($val) || $val instanceof IntegrationProvider) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provider'");
    }

    /**
     * Gets the providerLimit property value. The Provider limit as enforced and 24-hour usage
     * @return ProviderLimitStatus|null
    */
    public function getProviderLimit(): ?ProviderLimitStatus {
        $val = $this->getBackingStore()->get('providerLimit');
        if (is_null($val) || $val instanceof ProviderLimitStatus) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerLimit'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the secretsRetiring property value. Names of the secret params that are rotating: a retiring value is still accepted beside the current one
     * @return array<string>|null
    */
    public function getSecretsRetiring(): ?array {
        $val = $this->getBackingStore()->get('secretsRetiring');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secretsRetiring'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('config', $this->getConfig());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('discardedAt', $this->getDiscardedAt());
        $writer->writeBooleanValue('enabled', $this->getEnabled());
        $writer->writeStringValue('hookUrl', $this->getHookUrl());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeBooleanValue('isDefault', $this->getIsDefault());
        $writer->writeObjectValue('maxPerDay', $this->getMaxPerDay());
        $writer->writeObjectValue('maxPerSecond', $this->getMaxPerSecond());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeObjectValue('params', $this->getParams());
        $writer->writeObjectValue('preset', $this->getPreset());
        $writer->writeEnumValue('provider', $this->getProvider());
        $writer->writeObjectValue('providerLimit', $this->getProviderLimit());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeCollectionOfPrimitiveValues('secretsRetiring', $this->getSecretsRetiring());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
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
     * Sets the channel property value. Delivery channel
     * @param IntegrationChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?IntegrationChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the config property value. Provider config (secrets redacted)
     * @param IntegrationConfig|null $value Value to set for the config property.
    */
    public function setConfig(?IntegrationConfig $value): void {
        $this->getBackingStore()->set('config', $value);
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the discardedAt property value. When the integration was deleted (discarded); null while it is kept. A deleted integration is no longer listed, is read-only and cannot be restored, but stays readable by id for the history that names it; it is never the default, takes no new work, and its hook still reads the provider's callbacks.
     * @param Timestamp|null $value Value to set for the discardedAt property.
    */
    public function setDiscardedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('discardedAt', $value);
    }

    /**
     * Sets the enabled property value. Whether this integration may be used for sending
     * @param bool|null $value Value to set for the enabled property.
    */
    public function setEnabled(?bool $value): void {
        $this->getBackingStore()->set('enabled', $value);
    }

    /**
     * Sets the hookUrl property value. Where the provider posts this Integration's callbacks: paste it into the provider. The key in it is an address, not the authentication (the Preset's signature or secret is)
     * @param string|null $value Value to set for the hookUrl property.
    */
    public function setHookUrl(?string $value): void {
        $this->getBackingStore()->set('hookUrl', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the isDefault property value. Whether this is the default provider for its channel
     * @param bool|null $value Value to set for the isDefault property.
    */
    public function setIsDefault(?bool $value): void {
        $this->getBackingStore()->set('isDefault', $value);
    }

    /**
     * Sets the maxPerDay property value. Provider limit set on the Integration: most messages per rolling 24 hours; null means none
     * @param IntegrationResource_maxPerDay|null $value Value to set for the maxPerDay property.
    */
    public function setMaxPerDay(?IntegrationResource_maxPerDay $value): void {
        $this->getBackingStore()->set('maxPerDay', $value);
    }

    /**
     * Sets the maxPerSecond property value. Provider limit set on the Integration: most messages per second; null means none
     * @param IntegrationResource_maxPerSecond|null $value Value to set for the maxPerSecond property.
    */
    public function setMaxPerSecond(?IntegrationResource_maxPerSecond $value): void {
        $this->getBackingStore()->set('maxPerSecond', $value);
    }

    /**
     * Sets the name property value. Human-readable label
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the params property value. The Preset's params as saved. A secret param (`writeOnly` in the Preset's schema) is shown as `********`, never its value
     * @param JsonObject|null $value Value to set for the params property.
    */
    public function setParams(?JsonObject $value): void {
        $this->getBackingStore()->set('params', $value);
    }

    /**
     * Sets the preset property value. The Preset this Integration's provider callbacks are read with; null when it receives none
     * @param IntegrationResource_preset|null $value Value to set for the preset property.
    */
    public function setPreset(?IntegrationResource_preset $value): void {
        $this->getBackingStore()->set('preset', $value);
    }

    /**
     * Sets the provider property value. Concrete provider
     * @param IntegrationProvider|null $value Value to set for the provider property.
    */
    public function setProvider(?IntegrationProvider $value): void {
        $this->getBackingStore()->set('provider', $value);
    }

    /**
     * Sets the providerLimit property value. The Provider limit as enforced and 24-hour usage
     * @param ProviderLimitStatus|null $value Value to set for the providerLimit property.
    */
    public function setProviderLimit(?ProviderLimitStatus $value): void {
        $this->getBackingStore()->set('providerLimit', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. A provider's reading of the integration (its quota, standing and refusal) does not move it
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the secretsRetiring property value. Names of the secret params that are rotating: a retiring value is still accepted beside the current one
     * @param array<string>|null $value Value to set for the secretsRetiring property.
    */
    public function setSecretsRetiring(?array $value): void {
        $this->getBackingStore()->set('secretsRetiring', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
