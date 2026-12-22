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

/**
 * A started Key rotation, with the Integration as it stands under the new key
*/
class IntegrationKeyRotation implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new IntegrationKeyRotation and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return IntegrationKeyRotation
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): IntegrationKeyRotation {
        return new IntegrationKeyRotation();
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
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'integration' => fn(ParseNode $n) => $o->setIntegration($n->getObjectValue([IntegrationResource::class, 'createFromDiscriminatorValue'])),
            'previousKeyExpiresAt' => fn(ParseNode $n) => $o->setPreviousKeyExpiresAt($n->getDateTimeValue()),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the id property value. The id of the rotation, as `keyRotationId`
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
     * Gets the integration property value. The Integration under its new key: its `hookUrl` is the one to paste into the provider
     * @return IntegrationResource|null
    */
    public function getIntegration(): ?IntegrationResource {
        $val = $this->getBackingStore()->get('integration');
        if (is_null($val) || $val instanceof IntegrationResource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integration'");
    }

    /**
     * Gets the previousKeyExpiresAt property value. Until when the previous hook URL keeps accepting callbacks
     * @return DateTime|null
    */
    public function getPreviousKeyExpiresAt(): ?DateTime {
        $val = $this->getBackingStore()->get('previousKeyExpiresAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previousKeyExpiresAt'");
    }

    /**
     * Gets the startedAt property value. When the rotation started
     * @return DateTime|null
    */
    public function getStartedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('startedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'startedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('integration', $this->getIntegration());
        $writer->writeDateTimeValue('previousKeyExpiresAt', $this->getPreviousKeyExpiresAt());
        $writer->writeDateTimeValue('startedAt', $this->getStartedAt());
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
     * Sets the id property value. The id of the rotation, as `keyRotationId`
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the integration property value. The Integration under its new key: its `hookUrl` is the one to paste into the provider
     * @param IntegrationResource|null $value Value to set for the integration property.
    */
    public function setIntegration(?IntegrationResource $value): void {
        $this->getBackingStore()->set('integration', $value);
    }

    /**
     * Sets the previousKeyExpiresAt property value. Until when the previous hook URL keeps accepting callbacks
     * @param DateTime|null $value Value to set for the previousKeyExpiresAt property.
    */
    public function setPreviousKeyExpiresAt(?DateTime $value): void {
        $this->getBackingStore()->set('previousKeyExpiresAt', $value);
    }

    /**
     * Sets the startedAt property value. When the rotation started
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
