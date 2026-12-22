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
 * A started secret rotation. The new secret is shown here once.
*/
class WebhookSecretRotation implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookSecretRotation and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookSecretRotation
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookSecretRotation {
        return new WebhookSecretRotation();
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
            'previousSecretExpiresAt' => fn(ParseNode $n) => $o->setPreviousSecretExpiresAt($n->getDateTimeValue()),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the previousSecretExpiresAt property value. Until when the previous secret keeps signing beside the new one
     * @return DateTime|null
    */
    public function getPreviousSecretExpiresAt(): ?DateTime {
        $val = $this->getBackingStore()->get('previousSecretExpiresAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previousSecretExpiresAt'");
    }

    /**
     * Gets the secret property value. The new signing secret. It is shown once: no read returns it afterwards.
     * @return string|null
    */
    public function getSecret(): ?string {
        $val = $this->getBackingStore()->get('secret');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secret'");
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
        $writer->writeDateTimeValue('previousSecretExpiresAt', $this->getPreviousSecretExpiresAt());
        $writer->writeStringValue('secret', $this->getSecret());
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
     * Sets the previousSecretExpiresAt property value. Until when the previous secret keeps signing beside the new one
     * @param DateTime|null $value Value to set for the previousSecretExpiresAt property.
    */
    public function setPreviousSecretExpiresAt(?DateTime $value): void {
        $this->getBackingStore()->set('previousSecretExpiresAt', $value);
    }

    /**
     * Sets the secret property value. The new signing secret. It is shown once: no read returns it afterwards.
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

    /**
     * Sets the startedAt property value. When the rotation started
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
