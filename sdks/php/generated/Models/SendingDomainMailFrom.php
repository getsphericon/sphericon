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
 * The custom MAIL FROM reported by the Provider
*/
class SendingDomainMailFrom implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingDomainMailFrom and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingDomainMailFrom
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingDomainMailFrom {
        return new SendingDomainMailFrom();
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
     * Gets the domain property value. The custom MAIL FROM domain, e.g. "bounce.mail.acme.com"
     * @return string|null
    */
    public function getDomain(): ?string {
        $val = $this->getBackingStore()->get('domain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'domain'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'domain' => fn(ParseNode $n) => $o->setDomain($n->getStringValue()),
            'onMxFailure' => fn(ParseNode $n) => $o->setOnMxFailure($n->getEnumValue(MxFailureBehavior::class)),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getEnumValue(MailFromStatus::class)),
        ];
    }

    /**
     * Gets the onMxFailure property value. What the Provider does with a send while its MX record fails
     * @return MxFailureBehavior|null
    */
    public function getOnMxFailure(): ?MxFailureBehavior {
        $val = $this->getBackingStore()->get('onMxFailure');
        if (is_null($val) || $val instanceof MxFailureBehavior) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'onMxFailure'");
    }

    /**
     * Gets the status property value. The Provider's status of it
     * @return MailFromStatus|null
    */
    public function getStatus(): ?MailFromStatus {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || $val instanceof MailFromStatus) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('domain', $this->getDomain());
        $writer->writeEnumValue('onMxFailure', $this->getOnMxFailure());
        $writer->writeEnumValue('status', $this->getStatus());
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
     * Sets the domain property value. The custom MAIL FROM domain, e.g. "bounce.mail.acme.com"
     * @param string|null $value Value to set for the domain property.
    */
    public function setDomain(?string $value): void {
        $this->getBackingStore()->set('domain', $value);
    }

    /**
     * Sets the onMxFailure property value. What the Provider does with a send while its MX record fails
     * @param MxFailureBehavior|null $value Value to set for the onMxFailure property.
    */
    public function setOnMxFailure(?MxFailureBehavior $value): void {
        $this->getBackingStore()->set('onMxFailure', $value);
    }

    /**
     * Sets the status property value. The Provider's status of it
     * @param MailFromStatus|null $value Value to set for the status property.
    */
    public function setStatus(?MailFromStatus $value): void {
        $this->getBackingStore()->set('status', $value);
    }

}
